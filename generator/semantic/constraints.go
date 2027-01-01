package semantic

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
)

type IntegerEncodingKind int

const (
	IntEncodingUnconstrained IntegerEncodingKind = iota
	IntEncodingSemiConstrained
	IntEncodingConstrained
	IntEncodingFixed
)

func (r *Resolver) IntegerEncoding(c *ast.Constraints) (IntegerEncodingKind, int, int, string, string) {
	if c == nil {
		return IntEncodingUnconstrained, 0, 0, "", ""
	}
	min, max := c.RangeMin, c.RangeMax
	var minRef, maxRef string
	hasMax := c.RangeMax != 0 || c.RangeMaxRef != ""
	hasMin := c.RangeMinSet || c.RangeMin != 0 || c.RangeMinRef != "" || hasMax
	if c.RangeMinRef != "" {
		minRef = SanitizeGoIdent(c.RangeMinRef)
		if v, ok := r.LookupConst(c.RangeMinRef); ok {
			min = v
			hasMin = true
		}
	}
	if c.RangeMaxRef != "" {
		maxRef = SanitizeGoIdent(c.RangeMaxRef)
		if v, ok := r.LookupConst(c.RangeMaxRef); ok {
			max = v
			hasMax = true
		}
	}
	switch {
	case hasMin && hasMax && max == min:
		return IntEncodingFixed, min, max, minRef, maxRef
	case hasMin && hasMax && max > min:
		return IntEncodingConstrained, min, max, minRef, maxRef
	case hasMin && !hasMax:
		return IntEncodingSemiConstrained, min, 0, minRef, ""
	default:
		return IntEncodingUnconstrained, 0, 0, "", ""
	}
}

func (r *Resolver) SizeRange(c *ast.Constraints) (min, max int, minRef, maxRef string) {
	min, max = 0, -1
	if c == nil {
		return 0, -1, "", ""
	}
	if c.SizeFixed > 0 {
		return c.SizeFixed, c.SizeFixed, "", ""
	}
	if c.SizeMin > 0 {
		min = c.SizeMin
	} else if c.SizeMinRef != "" {
		if v, ok := r.LookupConst(c.SizeMinRef); ok {
			min = v
			minRef = SanitizeGoIdent(c.SizeMinRef)
		}
	}
	if c.SizeMax > 0 {
		max = c.SizeMax
	} else if c.SizeMaxRef != "" {
		if v, ok := r.LookupConst(c.SizeMaxRef); ok {
			max = v
			maxRef = SanitizeGoIdent(c.SizeMaxRef)
		}
	}
	return min, max, minRef, maxRef
}

func (r *Resolver) LookupConst(name string) (int, bool) {
	if r.ConstByName == nil {
		return 0, false
	}
	v, ok := r.ConstByName[name]
	return v, ok
}
