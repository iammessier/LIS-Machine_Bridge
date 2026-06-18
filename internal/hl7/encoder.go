package hl7

import (
	"fmt"
	"strings"
	"time"
)

func EncodeACK(ack *ACK) string {

	var b strings.Builder

	timestamp := time.Now().Format("20060102150405")

	fmt.Fprintf(
		&b,
		"MSH|^~\\&|LIS|LAB|BS240E|LAB|%s||ACK^R01|%s|P|%s\r",
		timestamp,
		ack.Header.MessageID,
		ack.Header.Version,
	)

	fmt.Fprintf(
		&b,
		"MSA|%s|%s\r",
		ack.MSA.AcknowledgmentCode,
		ack.MSA.MessageControlID,
	)

	return b.String()

}