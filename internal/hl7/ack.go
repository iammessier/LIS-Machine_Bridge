package hl7

func BuildACK(msg *Message) *Message {

	return &Message{
		Header: MSH{
			EncodingCharacters: msg.Header.EncodingCharacters,
			SendingApplication: msg.Header.ReceivingApplication,
			SendingFacility:    msg.Header.ReceivingFacility,

			ReceivingApplication: msg.Header.SendingApplication,
			ReceivingFacility:    msg.Header.SendingFacility,

			ProcessingID: msg.Header.ProcessingID,
			Version:      msg.Header.Version,
			MessageType:  MessageTypeACK,
			MessageID:    msg.Header.MessageID,
		},

		MSA: &MSA{
			AcknowledgmentCode: AckCodeAA,
			MessageControlID:   msg.Header.MessageID,
		},
	}
}