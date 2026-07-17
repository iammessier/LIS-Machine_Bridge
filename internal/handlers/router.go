package handlers

import (
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/hl7"
)

type Router struct {
	host   Host
	result *ResultHandler
	query  *QueryHandler
	ack    *AckHandler
}

func NewRouter(host Host) *Router {
	return &Router{
		host:   host,
		result: &ResultHandler{host: host},
		query:  &QueryHandler{host: host},
		ack:    &AckHandler{host: host},
	}
}

func (r *Router) Handle(conn net.Conn, msg *hl7.Message, raw []byte, connectionID int64) error {
	switch msg.Header.MessageType {
	case hl7.MessageTypeORU:
		return r.result.Handle(conn, msg, connectionID)
	case hl7.MessageTypeQRY:
		return r.query.Handle(conn, msg, raw, connectionID)
	case hl7.MessageTypeACKQ:
		return r.ack.Handle(conn, msg, connectionID)
	default:
		log.Printf("%s unsupported message type: %s", r.host.Prefix(), msg.Header.MessageType)
		return nil
	}
}
