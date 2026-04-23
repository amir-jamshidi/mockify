package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "mockify",
	Short: "Mockify - instant mock API server for frontend developers",
	Long: color.New(color.FgCyan).Sprint(`
	███╗   ███╗ ██████╗  ██████╗██╗  ██╗██╗███████╗██╗   ██╗
	████╗ ████║██╔═══██╗██╔════╝██║ ██╔╝██║██╔════╝╚██╗ ██╔╝
	██╔████╔██║██║   ██║██║     █████╔╝ ██║█████╗   ╚████╔╝ 
	██║╚██╔╝██║██║   ██║██║     ██╔═██╗ ██║██╔══╝    ╚██╔╝  
	██║ ╚═╝ ██║╚██████╔╝╚██████╗██║  ██╗██║██║        ██║   
	╚═╝     ╚═╝ ╚═════╝  ╚═════╝╚═╝  ╚═╝╚═╝╚═╝        ╚═╝  
	`) + `
	Instant mock API server for frontend developers.
	Define your API in a YAML or JSON config file and start mocking!
	`,
}

func Executed() {

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(startCmd)
}
