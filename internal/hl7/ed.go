package hl7

type ED struct {
	SourceApplication string
	Type              string
	Subtype           string
	Encoding          string
	Data              []byte
}
