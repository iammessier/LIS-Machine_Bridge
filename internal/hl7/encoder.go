package hl7

import "strings"

func Encode(msg *Message) ([]byte, error) {

	var b strings.Builder

	// MSH is mandatory
	b.WriteString(encodeMSH(msg.Header))

	// ACK messages contain MSA
	if msg.MSA != nil {
		b.WriteString(encodeMSA(*msg.MSA))
	}

	return []byte(b.String()), nil
}
