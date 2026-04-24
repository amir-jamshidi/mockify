package cmd

import (
	"fmt"
	"mockify/internal/config"
	"os"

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

		if err := config.Validate(cfg); err != nil {
			color.New(color.FgHiRed).Fprintf(os.Stderr, "\n  ✗ %v\n\n", err)
		}

		if flagPort != 0 {
			cfg.Server.Port = flagPort
		}

		// if flagScenario != "" {
		// 	server
		// }

		return nil
	},
}

func init() {
	startCmd.Flags().StringVarP(&flagConfig, "config", "c", "mock.yaml", "Path to config file (.yaml , .yml or .json)")
	startCmd.Flags().IntVarP(&flagPort, "port", "p", 0, "Port to listen on (overrides config)")
	startCmd.Flags().BoolVarP(&flagWatch, "watch", "w", true, "Watch config file for changes and hot reload")
	startCmd.Flags().StringVarP(&flagScenario, "scenario", "s", "normal", "Initial scenatio (normal, error, slow)")
}
