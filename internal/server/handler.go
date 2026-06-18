package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

func (s *Server) handleMessage(conn net.Conn, raw []byte) {

	msg, err := hl7.Parse(raw)
	if err != nil {
		log.Println(err)
		return
	}

	

	log.Println("========== HL7 Parsed ==========")

	log.Printf("Message Type : %s", msg.Header.MessageType)
	log.Printf("Message ID   : %s", msg.Header.MessageID)
	log.Printf("Version      : %s", msg.Header.Version)

	if len(msg.Orders) > 0 {
		log.Printf("Sample ID    : %s", msg.Orders[0].SampleID)
		log.Printf("Specimen     : %s", msg.Orders[0].Specimen)
	}

	for _, r := range msg.Results {

		log.Println("------------------------------")
		log.Printf("Test Code    : %s", r.TestCode)
		log.Printf("Test Name    : %s", r.TestName)
		log.Printf("Value        : %s", r.Value)
		log.Printf("Unit         : %s", r.Unit)
		log.Printf("Flag         : %s", r.Flag)
		log.Printf("Status       : %s", r.Status)

	}

	log.Println("===============================")

}