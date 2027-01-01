package ast

// Kind identifies the ASN.1 type class.
type Kind string

const (
	KindInteger          Kind = "INTEGER"
	KindBoolean          Kind = "BOOLEAN"
	KindNull             Kind = "NULL"
	KindOctetString      Kind = "OCTET STRING"
	KindBitString        Kind = "BIT STRING"
	KindEnumerated       Kind = "ENUMERATED"
	KindSequence         Kind = "SEQUENCE"
	KindChoice           Kind = "CHOICE"
	KindSequenceOf       Kind = "SEQUENCE OF"
	KindObjectIdentifier Kind = "OBJECT IDENTIFIER"
	KindRef              Kind = "REF"
	KindClassRef         Kind = "CLASSREF"

	// Constrained string types
	KindPrintableString Kind = "PrintableString"
	KindVisibleString   Kind = "VisibleString"
	KindUTF8String      Kind = "UTF8String"
	KindIA5String       Kind = "IA5String"
	KindNumericString   Kind = "NumericString"
)
