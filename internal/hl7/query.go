package hl7

// SampleIDFromQuery extracts the requested sample identifier from QRD/QRF segments.
func SampleIDFromQuery(msg *Message) string {
	if msg.Query != nil && msg.Query.WhoSubjectFilter != "" {
		return msg.Query.WhoSubjectFilter
	}

	if msg.Filter != nil {
		if msg.Filter.Barcode != "" {
			return msg.Filter.Barcode
		}
		if msg.Filter.OtherSubjectFilter != "" {
			return msg.Filter.OtherSubjectFilter
		}
	}

	return ""
}

// AckMessageType returns the HL7 acknowledgment message type for an inbound message.
func AckMessageType(trigger string) string {
	switch trigger {
	case MessageTypeQRY:
		return MessageTypeACKQ
	case MessageTypeORU:
		return MessageTypeACK
	default:
		return MessageTypeACK
	}
}
