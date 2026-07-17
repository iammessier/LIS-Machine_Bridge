package hl7

import (
	"fmt"
	"time"
)

func encodeMSH(m MSH) string {

	timestamp := time.Now().Format("20060102150405")

	return fmt.Sprintf(
		"MSH|%s|%s|%s|%s|%s|%s||%s|%s|%s|%s\r",
		m.EncodingCharacters,
		m.SendingApplication,
		m.SendingFacility,
		m.ReceivingApplication,
		m.ReceivingFacility,
		timestamp,
		m.MessageType,
		m.MessageID,
		m.ProcessingID,
		m.Version,
	)
}
