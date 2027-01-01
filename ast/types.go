package ast

// Module represents a top-level ASN.1 module.
type Module struct {
	Name        string       `json:"name"`
	Imports     []Import     `json:"imports,omitempty"`
	Assignments []Assignment `json:"assignments"`
}

// Assignment represents a type, value, class, or object set assignment.
type Assignment struct {
	Name        string       `json:"name"`
	Type        *Type        `json:"type,omitempty"`
	ObjectClass *ObjectClass `json:"objectClass,omitempty"`
	ObjectSet   *ObjectSet   `json:"objectSet,omitempty"`
	Value       string       `json:"value,omitempty"`
}

// Import represents a symbol imported from another module.
type Import struct {
	Name   string `json:"name"`
	Module string `json:"module"`
}

// Type represents an ASN.1 type reference or built-in type.
type Type struct {
	Kind                   Kind          `json:"kind"`
	Name                   string        `json:"name,omitempty"`
	Fields                 []Field       `json:"fields,omitempty"`
	ElementType            *Type         `json:"elementType,omitempty"`
	EnumValues             []string      `json:"enumValues,omitempty"`
	NamedNumbers           []NamedNumber `json:"namedNumbers,omitempty"`
	Constraints            *Constraints  `json:"constraints,omitempty"`
	ContainingType         string        `json:"containingType,omitempty"`
	Extensible             bool          `json:"extensible,omitempty"`
	RootFieldCount         int           `json:"rootFieldCount,omitempty"`
	ExtensionGroups        [][]int       `json:"extensionGroups,omitempty"`
	ExtensionGroupExplicit []bool        `json:"extensionGroupExplicit,omitempty"`
	Parameters             []Parameter   `json:"parameters,omitempty"`
	ActualParameters       []Parameter   `json:"actualParameters,omitempty"`
	TableConstraint        string        `json:"tableConstraint,omitempty"`
}

// Field represents a member of a SEQUENCE, CHOICE, or SET.
type Field struct {
	Name         string `json:"name"`
	Type         Type   `json:"type"`
	Optional     bool   `json:"optional,omitempty"`
	Default      bool   `json:"default,omitempty"`
	DefaultValue string `json:"defaultValue,omitempty"`
}

// NamedNumber represents one entry of an INTEGER named number list,
// e.g. spare (0) in INTEGER { spare (0), highest (1) } (0..1).
type NamedNumber struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// Constraints represents ASN.1 type constraints.
type Constraints struct {
	SizeMin         int    `json:"sizeMin,omitempty"`
	SizeMax         int    `json:"sizeMax,omitempty"`
	SizeFixed       int    `json:"sizeFixed,omitempty"`
	SizeExtensible  bool   `json:"sizeExtensible,omitempty"`
	RangeMin        int    `json:"rangeMin,omitempty"`
	RangeMax        int    `json:"rangeMax,omitempty"`
	RangeExtensible bool   `json:"rangeExtensible,omitempty"`
	SizeMaxRef      string `json:"sizeMaxRef,omitempty"`
	SizeMinRef      string `json:"sizeMinRef,omitempty"`
	RangeMaxRef     string `json:"rangeMaxRef,omitempty"`
	RangeMinRef     string `json:"rangeMinRef,omitempty"`
	RangeMinSet     bool   `json:"rangeMinSet,omitempty"`
}

// Parameter represents a formal parameter in a parameterized type.
type Parameter struct {
	Name      string `json:"name"`
	Class     string `json:"class,omitempty"`
	Reference string `json:"reference,omitempty"`
}

// ObjectClass represents an ASN.1 Information Object Class definition.
type ObjectClass struct {
	Fields     []ObjectClassField `json:"fields"`
	WithSyntax []string           `json:"withSyntax,omitempty"`
}

// ObjectClassField represents a field in an Information Object Class.
type ObjectClassField struct {
	Name     string `json:"name"`
	Type     Type   `json:"type,omitempty"`
	Optional bool   `json:"optional,omitempty"`
	Unique   bool   `json:"unique,omitempty"`
}

// ObjectSet represents an ASN.1 Object Set definition.
type ObjectSet struct {
	Class  string           `json:"class"`
	Values []ObjectSetValue `json:"values"`
}

// ObjectSetValue represents a single object definition in an Object Set.
type ObjectSetValue struct {
	Fields []ObjectSetFieldValue `json:"fields"`
}

// ObjectSetFieldValue represents a field value in an Object Set.
type ObjectSetFieldValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Type  *Type  `json:"type,omitempty"`
}
