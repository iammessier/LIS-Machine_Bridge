package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (s *Server) sendACK(conn net.Conn, msg *hl7.Message) error {

	ack := hl7.BuildACK(msg)

	data, err := hl7.Encode(ack)
	if err != nil {
		return err
	}

	log.Println("========== ACK ==========")
	log.Println(string(data))
	log.Println("=========================")

	return mllp.WriteMessage(conn, data)
}