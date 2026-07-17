package hl7

func Parse(raw []byte) (*Message, error) {

	msg := &Message{}

	segments := splitSegments(raw)

	for _, fields := range segments {
		dispatch(msg, fields)
	}

	return msg, nil
}
