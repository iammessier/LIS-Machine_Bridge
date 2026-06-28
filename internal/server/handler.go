package server

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

func (s *Server) handleMessage(conn net.Conn, raw []byte) {
	s.logRawMessage(raw)

	msg, err := hl7.Parse(raw)
	analyzer := analyzers.Detect(msg)

	log.Printf("Analyzer: %s", analyzer)

	if err != nil {
		log.Println(err)
		return
	}

	s.logMessage(msg)

	if err := s.sendACK(conn, msg); err != nil {
		log.Println(err)
		return
	}

	// Future
	// s.saveRawMessage(msg)
	// s.storeResults(msg)
	// s.audit(msg)
}