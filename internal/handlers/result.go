package handlers

import (
	"context"
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

type ResultHandler struct {
	host Host
}

func (h *ResultHandler) Handle(conn net.Conn, msg *hl7.Message, connectionID int64) error {
	if err := h.host.Mapper().Normalize(msg); err != nil {
		log.Printf("%s normalize error: %v", h.host.Prefix(), err)
		return err
	}

	h.host.LogMessage(msg)

	ctx := context.Background()
	instanceID := h.host.Config().InstanceID
	_, _, err := h.host.LIS().IngestORU(ctx, instanceID, connectionID, msg)
	if err != nil {
		log.Printf("%s ingest ORU error: %v", h.host.Prefix(), err)
		// still ACK below — instruments must not hang
	}

	return h.host.SendACK(conn, msg)
}
