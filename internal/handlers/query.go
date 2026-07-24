package handlers

import (
	"context"
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
	"github.com/iammessier/lis-machine-bridge/internal/analyzers/bs240e"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
)

type QueryHandler struct {
	host Host
}

func (h *QueryHandler) Handle(conn net.Conn, msg *hl7.Message, raw []byte, connectionID int64) error {
	if h.host.Config().Type == analyzers.BS240E {
		bs240e.NormalizeQuery(msg)
	}

	sampleID := hl7.SampleIDFromQuery(msg)
	h.host.LogQuery(msg, sampleID)
	ctx := context.Background()
	instanceID := h.host.Config().InstanceID

	if sampleID == "" {
		log.Printf("%s query missing sample ID", h.host.Prefix())
		return h.host.SendACK(conn, msg)
	}

	order, err := h.host.LIS().LookupBySampleID(ctx, instanceID, sampleID)
	if err != nil {
		log.Printf("%s lis lookup error: %v", h.host.Prefix(), err)
		return err
	}

	if h.host.Config().Type == analyzers.BS240E {
		return h.handleBS240E(conn, msg, raw, order, connectionID)
	}

	if order == nil {
		log.Printf("%s no order found for sample %s", h.host.Prefix(), sampleID)
		return h.host.SendACK(conn, msg)
	}

	return h.host.SendACK(conn, msg)
}

func (h *QueryHandler) handleBS240E(conn net.Conn, msg *hl7.Message, raw []byte, order *lis.Order, connectionID int64) error {
	found := order != nil

	qck := bs240e.BuildQCK(msg, found)
	if err := h.host.SendMLLP(conn, qck, hl7.MessageTypeQCK); err != nil {
		return err
	}

	if !found {
		log.Printf("%s sample not found in LIS", h.host.Prefix())
		return nil
	}

	dsr := bs240e.BuildDSR(msg, raw, order)
	if err := h.host.SendMLLP(conn, dsr, hl7.MessageTypeDSR); err != nil {
		return err
	}
	ctx := context.Background()
	instanceID := h.host.Config().InstanceID

	_, _, err := h.host.LIS().RecordOrderDownload(ctx, instanceID, connectionID, order, msg.Header.MessageID)
	if err != nil {
		log.Printf("%s track order download: %v", h.host.Prefix(), err)
	}
	return nil
}
