package server

import (
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

func (s *Server) logMessage(msg *hl7.Message) {
	log.Printf("%s ========== HL7 Parsed ==========", s.prefix())

	log.Printf("%s Message Type         : %s", s.prefix(), msg.Header.MessageType)
	log.Printf("%s Message ID           : %s", s.prefix(), msg.Header.MessageID)
	log.Printf("%s Version              : %s", s.prefix(), msg.Header.Version)

	log.Printf("%s Sending Application  : %s", s.prefix(), msg.Header.SendingApplication)
	log.Printf("%s Sending Facility     : %s", s.prefix(), msg.Header.SendingFacility)
	log.Printf("%s Receiving Application: %s", s.prefix(), msg.Header.ReceivingApplication)
	log.Printf("%s Receiving Facility   : %s", s.prefix(), msg.Header.ReceivingFacility)

	if len(msg.Orders) > 0 {
		log.Printf("%s Sample ID            : %s", s.prefix(), msg.Orders[0].SampleID())
		log.Printf("%s Specimen             : %s", s.prefix(), msg.Orders[0].Specimen)
	}

	for _, r := range msg.Results {
		log.Printf("%s ------------------------------", s.prefix())
		log.Printf("%s Test Code       : %s", s.prefix(), r.TestCode)
		log.Printf("%s Test Name       : %s", s.prefix(), r.TestName)
		log.Printf("%s Value           : %s", s.prefix(), r.Value)
		log.Printf("%s Unit            : %s", s.prefix(), r.Unit)
		log.Printf("%s Reference Range : %s", s.prefix(), r.ReferenceRange)
		log.Printf("%s Flag            : %s", s.prefix(), r.Flag)
		log.Printf("%s Status          : %s", s.prefix(), r.Status)
		if r.Attachment != nil {
			log.Printf("%s Attachment Type : %s", s.prefix(), r.Attachment.Type)
			log.Printf("%s Subtype         : %s", s.prefix(), r.Attachment.Subtype)
			log.Printf("%s Encoding        : %s", s.prefix(), r.Attachment.Encoding)
			log.Printf("%s Size            : %d bytes", s.prefix(), len(r.Attachment.Data))
		}
	}
	log.Printf("%s ===============================", s.prefix())
}
