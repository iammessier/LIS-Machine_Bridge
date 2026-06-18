package hl7

type MSH struct {
	MessageType string
	MessageID   string
	Version     string
	Timestamp   string
}

type PID struct {
	PatientID string
	Name      string
}

type OBR struct {
	SetID      string
	SampleID   string
	Specimen   string
	CollectionTime string
}

type OBX struct {
	SetID      string
	ValueType  string
	TestCode   string
	TestName   string
	Value     string
	Unit       string
	ReferenceRange string
	Flag       string
	Status     string
	ResultTime string
}

type MSA struct {
	AcknowledgmentCode string
	MessageControlID   string
}