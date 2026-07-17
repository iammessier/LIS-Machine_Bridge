package hl7

// Segment Names
const (
	SegmentMSH = "MSH"
	SegmentPID = "PID"
	SegmentOBR = "OBR"
	SegmentOBX = "OBX"
	SegmentMSA = "MSA"
	SegmentQRD = "QRD"
	SegmentQRF = "QRF"
	SegmentQAK = "QAK"
	SegmentERR = "ERR"
	SegmentDSP = "DSP"
	SegmentDSC = "DSC"
)

// ----------------------------
// MSH Fields
// ----------------------------
const (
	MSHEncodingChars = 1
	MSHSendingApp    = 2
	MSHSendingFac    = 3
	MSHReceivingApp  = 4
	MSHReceivingFac  = 5
	MSHTimestamp     = 6
	MSHMessageType   = 8
	MSHMessageID     = 9
	MSHProcessingID  = 10
	MSHVersion       = 11
)

// ----------------------------
// PID Fields
// ----------------------------
const (
	PIDSetID     = 1
	PIDPatientID = 3
	PIDName      = 5
)

// ----------------------------
// OBR Fields
// ----------------------------
const (
	OBRSetID             = 1
	OBRPlacerOrderNumber = 2
	OBRFillerOrderNumber = 3
	OBRUniversalID       = 4
	OBRObservationTime   = 7
	OBRCollectionTime    = 14
	OBRSpecimen          = 15
)

// ----------------------------
// OBX Fields
// ----------------------------
const (
	OBXSetID         = 1
	OBXValueType     = 2
	OBXTestCode      = 3
	OBXTestName      = 4
	OBXValue         = 5
	OBXUnit          = 6
	OBXReference     = 7
	OBXFlag          = 8
	OBXStatus        = 11
	OBXPreviousValue = 13
	OBXResultTime    = 14
)

// ----------------------------
// QRD Fields
// ----------------------------
const (
	QRDQueryDateTime          = 1
	QRDQueryFormatCode        = 2
	QRDQueryPriority          = 3
	QRDQueryID                = 4
	QRDQuantityLimitedRequest = 7
	QRDWhoSubjectFilter       = 8
	QRDWhatSubjectFilter      = 9
	QRDWhatDepartmentDataCode = 10
)

// ----------------------------
// QRF Fields
// ----------------------------
const (
	QRFWhereSubjectFilter    = 1
	QRFWhenDataStartDateTime = 2
	QRFWhenDataEndDateTime   = 3
	QRFWhatUserQualifier     = 4
	QRFOtherSubjectFilter    = 5
	QRFBarcode               = 15
)

// ----------------------------
// MSA Fields
// ----------------------------
const (
	MSAAcknowledgmentCode = 1
	MSAMessageControlID   = 2
)

// ----------------------------
// HL7 Message Types
// ----------------------------
const (
	MessageTypeORU  = "ORU^R01"
	MessageTypeACK  = "ACK^R01"
	MessageTypeQRY  = "QRY^Q02"
	MessageTypeQCK  = "QCK^Q02"
	MessageTypeACKQ = "ACK^Q03"
	MessageTypeDSR  = "DSR^Q03"
)

// ----------------------------
// HL7 ACK Codes
// ----------------------------
const (
	AckCodeAA = "AA" // Application Accept
	AckCodeAE = "AE" // Application Error
	AckCodeAR = "AR" // Application Reject
)

const (
	SB byte = 0x0B // Start Block (VT)
	EB byte = 0x1C // End Block (FS)
	CR byte = 0x0D // Carriage Return
)

const (
	ValueTypeNM = "NM"
	ValueTypeST = "ST"
	ValueTypeTX = "TX"
	ValueTypeFT = "FT"
	ValueTypeCE = "CE"
	ValueTypeED = "ED"
)
