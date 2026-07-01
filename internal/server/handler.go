package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

func (s *Server) handleMessage(conn net.Conn, raw []byte) {
	s.logRawMessage(raw)

	msg, err := hl7.Parse(raw)
	if err != nil {
		log.Printf("%s parse error: %v", s.prefix(), err)
		return
	}

	log.Printf("%s Analyzer: %s (type=%s)", s.prefix(), s.config.Name, s.config.Type)

	if err := s.mapper.Normalize(msg); err != nil {
		log.Printf("%s normalize error: %v", s.prefix(), err)
		return
	}

	s.logMessage(msg)

	if err := s.sendACK(conn, msg); err != nil {
		log.Printf("%s ack error: %v", s.prefix(), err)
		return
	}

	// Future
	// s.saveRawMessage(msg)
	// s.storeResults(msg)
	// s.audit(msg)
}
