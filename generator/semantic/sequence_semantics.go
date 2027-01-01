package semantic

import (
	"regexp"
	"strings"

	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

func (r *Resolver) SequenceRootFields(t *ast.Type) []ast.Field {
	if t == nil {
		return nil
	}
	rootCount := len(t.Fields)
	if t.Extensible {
		rootCount = t.RootFieldCount
	}
	if rootCount > len(t.Fields) {
		rootCount = len(t.Fields)
	}
	return t.Fields[:rootCount]
}

func (r *Resolver) SequenceExtensionFields(t *ast.Type) []ast.Field {
	if t == nil {
		return nil
	}
	rootCount := len(r.SequenceRootFields(t))
	if rootCount >= len(t.Fields) {
		return nil
	}
	return t.Fields[rootCount:]
}

func (r *Resolver) SequencePreservesUnknownExtensionRaw(a ast.Assignment) bool {
	return a.Type != nil && a.Type.Kind == ast.KindSequence && a.Type.Extensible && len(r.SequenceExtensionFields(a.Type)) == 0
}

// IsExtensionCatchAllFieldName returns true if the field name follows
// 3GPP convention for trailing extension catch-all fields.
// RRC uses "nonCriticalExtension" / "lateNonCriticalExtension";
// NGAP uses "iE-Extensions".
func IsExtensionCatchAllFieldName(name string) bool {
	switch name {
	case "nonCriticalExtension", "lateNonCriticalExtension", "iE-Extensions":
		return true
	}
	return false
}

// IsExtensionContainerType returns true if t is a container type that can
// hold protocol extension data. Accepts SEQUENCE OF (NGAP iE-Extensions),
// SEQUENCE (RRC version-chain IEs like RRCReconfiguration-v*-IEs), and
// REF types which resolve to one of the above.
func (r *Resolver) IsExtensionContainerType(t ast.Type) bool {
	switch t.Kind {
	case ast.KindSequenceOf, ast.KindSequence, ast.KindRef:
		return true
	}
	return false
}

// IsVersionChainLink checks if f's type references another SEQUENCE that
// itself has a trailing catch-all field. This detects version chain members
// like RRCReconfiguration-v1530-IEs → RRCReconfiguration-v1540-IEs.
// Only the top-level type (e.r., RRCReconfiguration-IEs) should get trailing
// raw treatment; version chain members decode their nonCriticalExtension
// normally so the chain can be traversed recursively.
func (r *Resolver) IsVersionChainLink(a ast.Assignment, f ast.Field) bool {
	// Only applies when the field references another type
	if f.Type.Kind != ast.KindRef {
		return false
	}
	// The current assignment must also end with a trailing catch-all field
	// (i.e., it is itself a version chain member). Top-level types like
	// RRCReconfiguration-IEs have a different naming pattern.
	if !r.AssignmentEndsWithCatchAll(a) {
		return false
	}
	// Check that the referenced type also has a trailing catch-all field
	ref := r.FindAssignment(f.Type.Name)
	if ref == nil || ref.Type == nil || ref.Type.Kind != ast.KindSequence {
		return false
	}
	fields := ref.Type.Fields
	if len(fields) == 0 {
		return false
	}
	last := fields[len(fields)-1]
	return last.Optional && IsExtensionCatchAllFieldName(last.Name)
}

// AssignmentEndsWithCatchAll checks whether the SEQUENCE assignment ends with
// an optional field whose name matches a catch-all pattern (nonCriticalExtension
// or iE-Extensions) AND the assignment name follows the version chain pattern
// (e.r., RRCReconfiguration-v1530-IEs). Top-level types like RRCReconfiguration-IEs
// are NOT version chain members.
func (r *Resolver) AssignmentEndsWithCatchAll(a ast.Assignment) bool {
	if a.Type == nil || a.Type.Kind != ast.KindSequence {
		return false
	}
	fields := a.Type.Fields
	if len(fields) == 0 {
		return false
	}
	last := fields[len(fields)-1]
	if !last.Optional || !IsExtensionCatchAllFieldName(last.Name) {
		return false
	}
	// Version chain members have a version marker in their name like "-v1530-IEs"
	// Top-level types like "-IEs" without version marker are NOT chain members.
	return versionChainNamePattern.MatchString(a.Name)
}

// versionChainNamePattern matches version chain member names like
// RRCReconfiguration-v1530-IEs, RRCSetup-v1700-IEs, etc.
var versionChainNamePattern = regexp.MustCompile(`[-_]v\d+`)

// SequenceHasTrailingRawField detects trailing catch-all extension fields
// by their position (last field in SEQUENCE), optionality, name pattern,
// and container type — instead of hardcoded assignment+field names.
func (r *Resolver) SequenceHasTrailingRawField(a ast.Assignment, f ast.Field) bool {
	// A table-constrained container has a known count and typed entries. It
	// must consume its own fields instead of the rest of the parent buffer.
	if r.IsTableConstrainedContainer(f.Type) {
		return false
	}
	// Field must be OPTIONAL
	if !f.Optional {
		return false
	}
	// Must be the last field in the SEQUENCE
	fields := a.Type.Fields
	if len(fields) == 0 || fields[len(fields)-1].Name != f.Name {
		return false
	}
	// Field name must match known extension catch-all patterns
	if !IsExtensionCatchAllFieldName(f.Name) {
		return false
	}
	// Skip version chain members: if the field's type references another SEQUENCE
	// that also has a trailing catch-all field (version chain link), this is not
	// the terminal catch-all. The top-level type already captures all remaining bits.
	if r.IsVersionChainLink(a, f) {
		return false
	}
	// Field type must be a container that can hold extension data
	return r.IsExtensionContainerType(f.Type)
}

func ParseBitStringLiteral(value string) ([]byte, int64, bool) {
	s := strings.TrimSpace(value)
	if len(s) < 3 || s[0] != '\'' {
		return nil, 0, false
	}
	suffix := s[len(s)-1]
	body := strings.ReplaceAll(s[1:len(s)-2], " ", "")
	var bitLen int64
	switch suffix {
	case 'B', 'b':
		for i := 0; i < len(body); i++ {
			if body[i] != '0' && body[i] != '1' {
				return nil, 0, false
			}
		}
		bitLen = int64(len(body))
	case 'H', 'h':
		for i := 0; i < len(body); i++ {
			c := body[i]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return nil, 0, false
			}
		}
		bitLen = int64(len(body) * 4)
	default:
		return nil, 0, false
	}
	data := make([]byte, (bitLen+7)/8)
	bitPos := 0
	for i := 0; i < len(body); i++ {
		c := body[i]
		if suffix == 'H' || suffix == 'h' {
			var nibble int
			switch {
			case c >= '0' && c <= '9':
				nibble = int(c - '0')
			case c >= 'a' && c <= 'f':
				nibble = int(c-'a') + 10
			default:
				nibble = int(c-'A') + 10
			}
			for shift := 3; shift >= 0; shift-- {
				if nibble&(1<<shift) != 0 {
					data[bitPos/8] |= 1 << (7 - uint(bitPos%8))
				}
				bitPos++
			}
			continue
		}
		if c == '1' {
			data[bitPos/8] |= 1 << (7 - uint(bitPos%8))
		}
		bitPos++
	}
	return data, bitLen, true
}
