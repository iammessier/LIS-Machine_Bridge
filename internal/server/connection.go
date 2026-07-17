package server

import (
	"context"
	"log"
	"net"
	"strconv"

	"github.com/iammessier/lis-machine-bridge/internal/mllp"
)

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	remoteIP, remotePort := splitRemoteAddr(conn.RemoteAddr())
	ctx := context.Background()
	connectionID, err := s.store.OpenConnection(ctx, s.config.InstanceID, remoteIP, remotePort)

	if err != nil {
		log.Printf("%s open connection in DB: %v", s.prefix(), err)
		return
	}

	disconnectReason := "closed"

	defer func() {
		if err := s.store.CloseConnection(ctx, connectionID, disconnectReason); err != nil {
			log.Printf("%s close connection in DB: %v", s.prefix(), err)
		}
	}()

	log.Printf("%s Connected: %s (connection_id=%d)", s.prefix(), conn.RemoteAddr(), connectionID)

	for {
		msg, err := mllp.ReadMessage(conn)
		if err != nil {
			disconnectReason = "read_error"
			log.Printf("%s %v", s.prefix(), err)
			return
		}

		s.handleMessage(conn, msg, connectionID)
	}
}

func splitRemoteAddr(addr net.Addr) (ip string, port int) {
	host, portStr, err := net.SplitHostPort(addr.String())
	if err != nil {
		return addr.String(), 0
	}
	p, _ := strconv.Atoi(portStr)
	return host, p
}
