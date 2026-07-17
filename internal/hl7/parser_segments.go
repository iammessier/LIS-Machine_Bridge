package hl7

func parseMSH(f []string) MSH {

	return MSH{
		EncodingCharacters: field(f, MSHEncodingChars),

		SendingApplication: field(f, MSHSendingApp),
		SendingFacility:    field(f, MSHSendingFac),

		ReceivingApplication: field(f, MSHReceivingApp),
		ReceivingFacility:    field(f, MSHReceivingFac),

		Timestamp: field(f, MSHTimestamp),

		MessageType: field(f, MSHMessageType),
		MessageID:   field(f, MSHMessageID),

		ProcessingID: field(f, MSHProcessingID),
		Version:      field(f, MSHVersion),
	}
}

func parsePID(f []string) PID {

	return PID{
		PatientID: field(f, PIDPatientID),
		Name:      field(f, PIDName),
	}
}

func parseOBR(f []string) OBR {

	return OBR{
		SetID:             field(f, OBRSetID),
		PlacerOrderNumber: field(f, OBRPlacerOrderNumber),
		FillerOrderNumber: field(f, OBRFillerOrderNumber),
		CollectionTime:    field(f, OBRCollectionTime),
		Specimen:          field(f, OBRSpecimen),
	}
}

func parseOBX(f []string) OBX {

	obx := OBX{
		SetID:          field(f, OBXSetID),
		ValueType:      field(f, OBXValueType),
		TestCode:       field(f, OBXTestCode),
		TestName:       field(f, OBXTestName),
		Value:          field(f, OBXValue),
		Unit:           field(f, OBXUnit),
		ReferenceRange: field(f, OBXReference),
		Flag:           field(f, OBXFlag),
		Status:         field(f, OBXStatus),
		ResultTime:     field(f, OBXResultTime),
	}

	switch obx.ValueType {

	case ValueTypeED:

		attachment, err := parseED(field(f, OBXValue))
		if err == nil {
			obx.Attachment = attachment
		}

	default:
		obx.Value = field(f, OBXValue)
	}

	return obx
}
