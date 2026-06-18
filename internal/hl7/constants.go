package hl7

// Segment Names
const (
	SegmentMSH = "MSH"
	SegmentPID = "PID"
	SegmentOBR = "OBR"
	SegmentOBX = "OBX"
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
	PIDSetID    = 1
	PIDPatientID = 3
	PIDName      = 5
)

// ----------------------------
// OBR Fields
// ----------------------------
const (
	OBRSetID          = 1
	OBRSampleID       = 2
	OBRUniversalID    = 4
	OBRCollectionTime = 14
	OBRSpecimen       = 15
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