package server

import "log"

func (s *Server) logRawMessage(raw []byte) {

	log.Println("========== RAW HL7 ==========")
	log.Println(string(raw))
	log.Println("=============================")

}