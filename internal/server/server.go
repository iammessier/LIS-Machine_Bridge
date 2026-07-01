package server

import (
	"errors"
	"fmt"
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
)

type Server struct {
	config   analyzers.Config
	mapper   analyzers.Mapper
	listener net.Listener
}

func New(cfg analyzers.Config) *Server {
	return &Server{
		config: cfg,
		mapper: analyzers.MapperFor(cfg.Type),
	}
}

func (s *Server) prefix() string {
	return fmt.Sprintf("[%s]", s.config.Name)
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.config.ListenAddr())
	if err != nil {
		return err
	}

	s.listener = listener

	log.Printf("%s Listening on %s (type=%s id=%s)", s.prefix(), s.config.ListenAddr(), s.config.Type, s.config.ID)

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			log.Printf("%s accept error: %v", s.prefix(), err)
			continue
		}

		log.Printf("%s Machine connected: %s", s.prefix(), conn.RemoteAddr())

		go s.handleConnection(conn)
	}
}

func (s *Server) Stop() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}
