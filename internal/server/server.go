package server

import (
	"mockify/internal/config"
	"net/http"
	"sync"
)

type Server struct {
	httpServer *http.Server
	cfg        *config.Config
	configPath string
	mu         sync.Mutex
}

func New(cfg *config.Config, configPath string) *Server {
	return &Server{
		cfg:        cfg,
		configPath: configPath,
	}
}

func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// configDir := filepath.Dir(s.configPath);

	return nil

}
