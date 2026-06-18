package hl7

func parseMSH(f []string) MSH {

	return MSH{
		MessageType: field(f, MSHMessageType),
		MessageID:   field(f, MSHMessageID),
		Version:     field(f, MSHVersion),
		Timestamp:   field(f, MSHTimestamp),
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
		SetID:          field(f, OBRSetID),
		SampleID:       field(f, OBRSampleID),
		CollectionTime: field(f, OBRCollectionTime),
		Specimen:       field(f, OBRSpecimen),
	}
}

func parseOBX(f []string) OBX {

	return OBX{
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
}