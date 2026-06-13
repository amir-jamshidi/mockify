package server

import (
	"context"
	"fmt"
	"mockify/internal/config"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/fatih/color"
)

type Server struct {
	httpServer *http.Server
	listener   net.Listener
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

	return s.startLocked(true)
}

func (s *Server) Reload(newCfg *config.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := s.httpServer.Shutdown(ctx); err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("could not stop server for reload: %w", err)
		}
	}

	s.cfg = newCfg
	s.httpServer = nil
	s.listener = nil

	if err := s.startLocked(false); err != nil {
		return err
	}

	color.New(color.FgHiYellow).Println("\n  ↻  Config reloaded!")
	printRouteList(s.cfg, true)
	return nil

}

func (s *Server) Stop() {
	if s.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.httpServer.Shutdown(ctx)
		s.httpServer = nil
		s.listener = nil
	}
}

func (s *Server) startLocked(showBanner bool) error {
	configDir := filepath.Dir(s.configPath)
	router := buildRouter(s.cfg, configDir)

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.cfg.Server.Port))
	if err != nil {
		return fmt.Errorf("could not bind port %d: %w", s.cfg.Server.Port, err)
	}

	s.httpServer = &http.Server{Handler: router}
	s.listener = listener

	if showBanner {
		printBanner(s.cfg)
	}

	go func() {
		if err := s.httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Printf("\n[error] server crashed: %v\n", err)
		}
	}()

	return nil
}

func printBanner(cfg *config.Config) {
	cyan := color.New(color.FgHiCyan, color.Bold).SprintFunc()
	green := color.New(color.FgHiGreen, color.Bold).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Println()
	fmt.Printf("  %s  listening on %s\n",
		green("✓ Mockify"),
		cyan(fmt.Sprintf("http://localhost:%d", cfg.Server.Port)),
	)
	if cfg.Server.CORS {
		fmt.Printf("  %s CORS enabled\n", gray("◦"))
	}
	if cfg.Server.Delay > 0 {
		fmt.Printf("  %s Global delay: %dms\n", gray("◦"), cfg.Server.Delay)
	}

	fmt.Println()
	printRouteList(cfg, false)
	fmt.Println()
	fmt.Printf("  %s\n\n", gray("──────────────────────────────────────────────"))
}

func printRouteList(cfg *config.Config, isHotReload bool) {
	gray := color.New(color.FgHiBlack).SprintFunc()
	fmt.Printf("  %s\n", gray("Routes:"))
	for _, r := range cfg.Routes {
		methodFn := methodColorFn(r.Method)
		delayStr := ""
		if r.Delay > 0 {
			delayStr = color.New(color.FgHiBlack).Sprintf("  (%dms)", r.Delay)
		}
		fmt.Printf("    %s  %s%s%s\n",
			methodFn(fmt.Sprintf("%-7s", r.Method)),
			cfg.Server.Base,
			r.Path,
			delayStr,
		)
	}
	if isHotReload {
		fmt.Printf("  %s\n\n", gray("──────────────────────────────────────────────"))
	}
}
