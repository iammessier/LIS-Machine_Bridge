package handlers

import (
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

	if err := h.host.SendACK(conn, msg); err != nil {
		log.Printf("%s ack error: %v", h.host.Prefix(), err)
		return err
	}

	return nil
}
