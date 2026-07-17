package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

func (s *Server) handleMessage(conn net.Conn, raw []byte, connectionID int64) {
	s.logRawMessage(raw)

	msg, err := hl7.Parse(raw)
	if err != nil {
		log.Printf("%s parse error: %v", s.prefix(), err)
		return
	}

	log.Printf("%s Analyzer: %s (type=%s) message: %s",
		s.prefix(), s.config.Name, s.config.Type, msg.Header.MessageType)

	if err := s.router.Handle(conn, msg, raw, connectionID); err != nil {
		log.Printf("%s handler error: %v", s.prefix(), err)
	}
}
