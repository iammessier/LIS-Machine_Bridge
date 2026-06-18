package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (s *Server) handleConnection(conn net.Conn) {

	defer conn.Close()

	log.Printf("Connected: %s", conn.RemoteAddr())

	for {

		msg, err := mllp.ReadMessage(conn)
		if err != nil {
			log.Println(err)
			return
		}

		s.handleMessage(conn, msg)

	}

}