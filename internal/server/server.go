package server

import (
	"errors"
	"fmt"
	"log"
	"net"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
	"github.com/iammessier/lis-machine-bridge/internal/handlers"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
	"github.com/iammessier/lis-machine-bridge/internal/store"
)

type Server struct {
	config   analyzers.Config
	mapper   analyzers.Mapper
	lis      *lis.Service
	store    *store.Store
	router   *handlers.Router
	listener net.Listener
}

func New(cfg analyzers.Config, lisSvc *lis.Service, st *store.Store) *Server {
	s := &Server{
		config: cfg,
		mapper: analyzers.MapperFor(cfg.Type),
		lis:    lisSvc,
		store:  st,
	}
	s.router = handlers.NewRouter(s)
	return s
}

func (s *Server) Prefix() string {
	return fmt.Sprintf("[%s]", s.config.Name)
}

func (s *Server) prefix() string {
	return s.Prefix()
}

func (s *Server) Config() analyzers.Config {
	return s.config
}

func (s *Server) Mapper() analyzers.Mapper {
	return s.mapper
}

func (s *Server) LIS() *lis.Service {
	return s.lis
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
