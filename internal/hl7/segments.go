package hl7

type MSH struct {
	EncodingCharacters string

	SendingApplication string
	SendingFacility    string

	ReceivingApplication string
	ReceivingFacility    string

	Timestamp string

	MessageType string
	MessageID   string

	ProcessingID string
	Version      string
}

type PID struct {
	PatientID string
	Name      string
}

type OBR struct {
	SetID             string
	PlacerOrderNumber string
	FillerOrderNumber string
	TestCode          string
	TestName          string
	Specimen          string
	CollectionTime    string
}

type OBX struct {
	SetID          string
	ValueType      string
	TestCode       string
	TestName       string
	Value          string
	Unit           string
	ReferenceRange string
	Flag           string
	Status         string
	ResultTime     string
	Attachment     *ED
}

type MSA struct {
	AcknowledgmentCode string
	MessageControlID   string
}

type QRD struct {
	QueryDateTime          string
	QueryFormatCode        string
	QueryPriority          string
	QueryID                string
	QuantityLimitedRequest string
	WhoSubjectFilter       string
	WhatSubjectFilter      string
	WhatDepartmentDataCode string
}

type QRF struct {
	WhereSubjectFilter    string
	WhenDataStartDateTime string
	WhenDataEndDateTime   string
	WhatUserQualifier     string
	OtherSubjectFilter    string
	Barcode               string
}

type QAK struct {
	QueryTag       string
	ResponseStatus string
}

type DSP struct {
	SetID        string
	DisplayLevel string
	DataLine     string
	LogicalBreak string
	ResultID     string
}
