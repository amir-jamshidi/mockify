package cmd

import (
	"fmt"
	"mockify/internal/config"
	"mockify/internal/server"
	"mockify/internal/watcher"
	"os"
	"os/signal"
	"syscall"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	flagConfig   string
	flagPort     int
	flagWatch    bool
	flagScenario string
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the mock API server",
	Example: `
	mockify start --config mock.yaml
	mockify start --config mock.json --port 4000
	mockify start --config mock.yaml --watch 
	mockify start --config mock.json --scenario error	
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(flagConfig)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if flagPort != 0 {
			cfg.Server.Port = flagPort
		}

		if err := config.Validate(cfg); err != nil {
			color.New(color.FgHiRed).Fprintf(os.Stderr, "\n  ✗ %v\n\n", err)
			return err
		}

		if flagScenario != "" {
			server.SetScenario(flagScenario)
			color.New(color.FgHiYellow).Printf("  ◦ Scenario: %s\n", flagScenario)
		}

		srv := server.New(cfg, flagConfig)
		if err := srv.Start(); err != nil {
			return fmt.Errorf("failed to start server: %w", err)
		}

		if flagWatch {
			if err := watcher.Watch(flagConfig, func(newCfg *config.Config) {
				if err := srv.Reload(newCfg); err != nil {
					color.New(color.FgHiRed).Printf("  ✗ reload failed: %v\n", err)
				}
			}); err != nil {
				color.New(color.FgHiYellow).Printf("  ⚠ could not start watcher: %v\n", err)
			}
		}

		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		defer signal.Stop(quit)
		<-quit

		fmt.Println()
		color.New(color.FgHiYellow).Println("  Shutting down...")
		srv.Stop()
		return nil
	},
}

func init() {
	startCmd.Flags().StringVarP(&flagConfig, "config", "c", "mock.yaml", "Path to config file (.yaml , .yml or .json)")
	startCmd.Flags().IntVarP(&flagPort, "port", "p", 0, "Port to listen on (overrides config)")
	startCmd.Flags().BoolVarP(&flagWatch, "watch", "w", true, "Watch config file for changes and hot reload")
	startCmd.Flags().StringVarP(&flagScenario, "scenario", "s", "normal", "Initial scenario (normal, error, slow)")
}
