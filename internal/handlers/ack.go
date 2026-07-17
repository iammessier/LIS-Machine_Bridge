package handlers

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

// AckHandler handles analyzer acknowledgments after order download (ACK^Q03).
type AckHandler struct {
	host Host
}

func (h *AckHandler) Handle(conn net.Conn, msg *hl7.Message, connectionID int64) error {
	log.Printf("%s received %s for message %s — order download complete",
		h.host.Prefix(), msg.Header.MessageType, msg.Header.MessageID)
	return nil
}
