package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (s *Server) SendACK(conn net.Conn, msg *hl7.Message) error {
	return s.sendACK(conn, msg)
}

func (s *Server) sendACK(conn net.Conn, msg *hl7.Message) error {
	ack := hl7.BuildACK(msg)

	data, err := hl7.Encode(ack)
	if err != nil {
		return err
	}

	log.Printf("%s ========== ACK (%s) ==========", s.prefix(), ack.Header.MessageType)
	log.Println(string(data))
	log.Printf("%s ==============================", s.prefix())

	return mllp.WriteMessage(conn, data)
}
