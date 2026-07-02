package server

import (
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

func (s *Server) LogMessage(msg *hl7.Message) {
	s.logMessage(msg)
}

func (s *Server) LogQuery(msg *hl7.Message, sampleID string) {
	log.Printf("%s ========== HL7 Query ==========", s.prefix())
	log.Printf("%s Message Type         : %s", s.prefix(), msg.Header.MessageType)
	log.Printf("%s Message ID           : %s", s.prefix(), msg.Header.MessageID)

	if msg.Query != nil {
		log.Printf("%s Query ID             : %s", s.prefix(), msg.Query.QueryID)
		log.Printf("%s Query Format         : %s", s.prefix(), msg.Query.QueryFormatCode)
		log.Printf("%s Query Priority       : %s", s.prefix(), msg.Query.QueryPriority)
		log.Printf("%s Who Subject Filter   : %s", s.prefix(), msg.Query.WhoSubjectFilter)
		log.Printf("%s What Subject Filter  : %s", s.prefix(), msg.Query.WhatSubjectFilter)
	}

	if msg.Filter != nil {
		log.Printf("%s QRF Barcode           : %s", s.prefix(), msg.Filter.Barcode)
		log.Printf("%s Other Subject Filter : %s", s.prefix(), msg.Filter.OtherSubjectFilter)
	}

	log.Printf("%s Requested Sample ID  : %s", s.prefix(), sampleID)
	log.Printf("%s ===============================", s.prefix())
}
