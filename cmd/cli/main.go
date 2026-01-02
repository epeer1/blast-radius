package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pr-impact-analyzer",
	Short: "Analyze Pull Requests for infrastructure and service impact",
	Long:  `A decision-support tool that analyzes changes to detect impact on services, APIs, and infrastructure.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Analysis starting...")
        // TODO: Wire up the scanner here
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
