package hl7

func BuildACK(msg *Message) *ACK {

	return &ACK{
		Header: MSH{
			MessageType: "ACK",
			MessageID:   msg.Header.MessageID,
			Version:     msg.Header.Version,
		},
		MSA: MSA{
			AcknowledgmentCode: "AA",
			MessageControlID:   msg.Header.MessageID,
		},
	}

}