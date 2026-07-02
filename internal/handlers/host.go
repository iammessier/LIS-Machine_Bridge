package handlers

import (
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
	"github.com/iammessier/lis-machine-bridge/internal/hl7"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
)

// Host provides server capabilities to message handlers without an import cycle.
type Host interface {
	Prefix() string
	Config() analyzers.Config
	Mapper() analyzers.Mapper
	LIS() *lis.Service
	LogMessage(*hl7.Message)
	LogQuery(*hl7.Message, string)
	SendACK(net.Conn, *hl7.Message) error
	SendMLLP(net.Conn, []byte, string) error
}
