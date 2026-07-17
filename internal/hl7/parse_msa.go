package hl7

func parseMSA(f []string) *MSA {

	return &MSA{
		AcknowledgmentCode: field(f, MSAAcknowledgmentCode),
		MessageControlID:   field(f, MSAMessageControlID),
	}
}
