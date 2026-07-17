package hl7

func BuildACK(msg *Message) *Message {
	return BuildACKFor(msg, AckMessageType(msg.Header.MessageType))
}

func BuildACKFor(msg *Message, ackType string) *Message {

	return &Message{
		Header: MSH{
			EncodingCharacters: msg.Header.EncodingCharacters,
			SendingApplication: msg.Header.ReceivingApplication,
			SendingFacility:    msg.Header.ReceivingFacility,

			ReceivingApplication: msg.Header.SendingApplication,
			ReceivingFacility:    msg.Header.SendingFacility,

			ProcessingID: msg.Header.ProcessingID,
			Version:      msg.Header.Version,
			MessageType:  ackType,
			MessageID:    msg.Header.MessageID,
		},

		MSA: &MSA{
			AcknowledgmentCode: AckCodeAA,
			MessageControlID:   msg.Header.MessageID,
		},
	}
}
