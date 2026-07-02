package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (s *Server) SendMLLP(conn net.Conn, data []byte, label string) error {
	log.Printf("%s ========== %s ==========", s.prefix(), label)
	log.Println(string(data))
	log.Printf("%s ==============================", s.prefix())
	return mllp.WriteMessage(conn, data)
}
