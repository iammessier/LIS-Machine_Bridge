package server

import (
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

func (s *Server) logMessage(msg *hl7.Message) {

	log.Println("========== HL7 Parsed ==========")

	log.Printf("Message Type         : %s", msg.Header.MessageType)
	log.Printf("Message ID           : %s", msg.Header.MessageID)
	log.Printf("Version              : %s", msg.Header.Version)

	log.Printf("Sending Application  : %s", msg.Header.SendingApplication)
	log.Printf("Sending Facility     : %s", msg.Header.SendingFacility)
	log.Printf("Receiving Application: %s", msg.Header.ReceivingApplication)
	log.Printf("Receiving Facility   : %s", msg.Header.ReceivingFacility)

	if len(msg.Orders) > 0 {
		log.Printf("Sample ID            : %s", msg.Orders[0].SampleID())
		log.Printf("Specimen             : %s", msg.Orders[0].Specimen)
	}

	for _, r := range msg.Results {

		log.Println("------------------------------")
		log.Printf("Test Code       : %s", r.TestCode)
		log.Printf("Test Name       : %s", r.TestName)
		log.Printf("Value           : %s", r.Value)
		log.Printf("Unit            : %s", r.Unit)
		log.Printf("Reference Range : %s", r.ReferenceRange)
		log.Printf("Flag            : %s", r.Flag)
		log.Printf("Status          : %s", r.Status)
		if r.Attachment != nil {

			log.Printf("Attachment Type : %s", r.Attachment.Type)
			log.Printf("Subtype         : %s", r.Attachment.Subtype)
			log.Printf("Encoding        : %s", r.Attachment.Encoding)
			log.Printf("Size            : %d bytes", len(r.Attachment.Data))
		}
	}
	log.Println("===============================")
}