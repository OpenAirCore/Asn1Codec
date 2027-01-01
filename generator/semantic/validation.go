package semantic

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"fmt"
	"reflect"
)

func ValidateModule(m *ast.Module) error {
	names := map[string]ast.Assignment{}
	for _, a := range m.Assignments {
		name := SanitizeGoIdent(a.Name)
		if previous, ok := names[name]; ok && !reflect.DeepEqual(previous, a) {
			return fmt.Errorf("ambiguous definition %q collides with %q", a.Name, previous.Name)
		}
		names[name] = a
	}
	return nil
}
