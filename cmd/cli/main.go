package main

import (
	"fmt"
	"os"
	"path/filepath"
	"pr-impact-analyzer/internal/graph"
	"pr-impact-analyzer/internal/report"
	"pr-impact-analyzer/internal/scanner"
	"strings"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pr-impact-analyzer",
	Short: "Analyze Pull Requests for infrastructure and service impact",
	Long:  `A decision-support tool that analyzes changes to detect impact on services, APIs, and infrastructure.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Analysis starting...")

		g := graph.NewGraph()
		goScanner := scanner.NewGoScanner()

		rootDir := "."
		if len(args) > 0 {
			rootDir = args[0]
		}

		err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				// Skip hidden dirs (like .git)
				if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
					return filepath.SkipDir
				}
				return nil
			}

			if goScanner.Supports(filepath.Ext(path)) {
				content, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				fmt.Printf("Scanning %s...\n", path)
				if err := goScanner.Scan(path, content, g); err != nil {
					fmt.Printf("Error scanning %s: %v\n", path, err)
				}
			}
			return nil
		})

		if err != nil {
			fmt.Printf("Walk error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(g.String())

		fmt.Println("Generating JSON report...")
		if err := report.GenerateJSON(g, "impact_report.json"); err != nil {
			fmt.Printf("Error generating report: %v\n", err)
		} else {
			fmt.Println("Report saved to impact_report.json")
		}

		fmt.Println("Generating HTML report...")
		if err := report.GenerateHTML(g, "impact_report.html"); err != nil {
			fmt.Printf("Error generating HTML: %v\n", err)
		} else {
			fmt.Println("Report saved to impact_report.html")
		}
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
