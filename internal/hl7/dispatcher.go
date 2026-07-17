package hl7

func dispatch(msg *Message, fields []string) {

	if len(fields) == 0 {
		return
	}

	switch fields[0] {

	case SegmentMSH:
		msg.Header = parseMSH(fields)

	case SegmentPID:
		msg.Patient = parsePID(fields)

	case SegmentOBR:
		msg.Orders = append(msg.Orders, parseOBR(fields))

	case SegmentOBX:
		msg.Results = append(msg.Results, parseOBX(fields))

	case SegmentMSA:
		msg.MSA = parseMSA(fields)

	case SegmentQRD:
		msg.Query = parseQRD(fields)

	case SegmentQRF:
		msg.Filter = parseQRF(fields)

	}

}
