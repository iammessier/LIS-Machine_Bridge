package hl7

import "fmt"

func encodeMSA(msa MSA) string {

	return fmt.Sprintf(
		"MSA|%s|%s\r",
		msa.AcknowledgmentCode,
		msa.MessageControlID,
	)
}
