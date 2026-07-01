package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	log.Printf("%s Connected: %s", s.prefix(), conn.RemoteAddr())

	for {
		msg, err := mllp.ReadMessage(conn)
		if err != nil {
			log.Printf("%s %v", s.prefix(), err)
			return
		}

		s.handleMessage(conn, msg)
	}
}
