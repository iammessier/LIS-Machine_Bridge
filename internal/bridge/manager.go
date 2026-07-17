package bridge

import (
	"context"
	"log"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
	"github.com/iammessier/lis-machine-bridge/internal/server"
	"github.com/iammessier/lis-machine-bridge/internal/store"
)

type Manager struct {
	configs []analyzers.Config
	lis     *lis.Service
	store   *store.Store
	servers []*server.Server
}

func NewManager(configs []analyzers.Config, lisSvc *lis.Service, st *store.Store) *Manager {
	return &Manager{configs: configs, lis: lisSvc, store: st}
}

func (m *Manager) Run(ctx context.Context) error {
	for _, cfg := range m.configs {
		srv := server.New(cfg, m.lis, m.store)
		m.servers = append(m.servers, srv)

		go func(s *server.Server, c analyzers.Config) {
			if err := s.Start(); err != nil {
				log.Printf("[%s] server stopped: %v", c.Name, err)
			}
		}(srv, cfg)
	}

	<-ctx.Done()
	return m.Stop()
}

func (m *Manager) Stop() error {
	for _, srv := range m.servers {
		if err := srv.Stop(); err != nil {
			log.Printf("stop error: %v", err)
		}
	}
	return nil
}
