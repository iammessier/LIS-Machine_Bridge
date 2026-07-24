package handlers

import (
	"log"
	"net"
	"context"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

// AckHandler handles analyzer acknowledgments after order download (ACK^Q03).
type AckHandler struct {
	host Host
}

func (h *AckHandler) Handle(conn net.Conn, msg *hl7.Message, connectionID int64) error {
	log.Printf("%s received %s for message %s — order download complete",
		h.host.Prefix(), msg.Header.MessageType, msg.Header.MessageID)

	controlID := msg.Header.MessageID
	if msg.MSA != nil && msg.MSA.MessageControlID != "" {
		controlID = msg.MSA.MessageControlID
	}

	ctx := context.Background()
	instanceID := h.host.Config().InstanceID
	if err := h.host.LIS().AcknowledgeOrderDownload(ctx, instanceID, controlID); err != nil {
		log.Printf("%s acknowledge order: %v", h.host.Prefix(), err)
	}
	return nil
}
