package server

import "log"

func (s *Server) logRawMessage(raw []byte) {
	log.Printf("%s ========== RAW HL7 ==========", s.prefix())
	log.Println(string(raw))
	log.Printf("%s =============================", s.prefix())
}
