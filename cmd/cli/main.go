package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"pr-impact-analyzer/internal/graph"
	"pr-impact-analyzer/internal/report"
	"pr-impact-analyzer/internal/scanner"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func shorten(s string) string {
	parts := strings.Split(s, string(os.PathSeparator))
	if len(parts) > 2 {
		return "..." + parts[len(parts)-1]
	}
	return s
}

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

		// ---------------------------------------------------------
		// REAL AGENTIC ANALYSIS (Line-Level Precision)
		// ---------------------------------------------------------
		fmt.Printf("\n%s\n", strings.Repeat("=", 70))
		fmt.Printf(" 🛡️  PR IMPACT ANALYSIS: SURGICAL (Line-Level)\n")
		fmt.Printf("%s\n", strings.Repeat("=", 70))

		var changedLines map[string][]int
		diffHash, _ := cmd.Flags().GetString("diff")

		if diffHash != "" {
			fmt.Printf("🔍  Fetching Diff for Commit: %s\n", diffHash)
			var err error
			changedLines, err = getChangedLinesFromGit(rootDir, diffHash)
			if err != nil {
				fmt.Printf("❌ Error parsing git diff: %v\n", err)
				return
			}
		} else {
			// Fallback Simulation
			fmt.Println("⚠️  No --diff provided. Using SIMULATION mode.")
			changedLines = map[string][]int{
				"external-repos\\hugo\\main.go":                        {33},
				"external-repos\\hugo\\cache\\dynacache\\dynacache.go": {337},
			}
		}

		fmt.Printf("\n📝  **MODIFIED LINES (Diff)**:\n")

		// 2. MAP LINES TO NODES (Surgical Locator)
		var startNodes []string

		for file, lines := range changedLines {
			for _, line := range lines {
				// Find the function that "owns" this line
				// Logic: Find node in this file with strict: Node.Line <= line
				// Pick the one closest to the line (Max Node.Line)
				var bestNode *graph.Node

				for _, n := range g.Nodes {
					// Normalize path check (Git returns forward slashes, Windows uses backslashes)
					// We iterate all nodes to find matches. In prod, use a file index.

					// Basic normalize: allow partial match
					nodeFile := filepath.ToSlash(n.File)
					diffFile := filepath.ToSlash(file)

					if strings.Contains(strings.ToLower(nodeFile), strings.ToLower(diffFile)) {
						if n.Line <= line {
							if bestNode == nil || n.Line > bestNode.Line {
								bestNode = n
							}
						}
					}
				}

				if bestNode != nil {
					fmt.Printf("   - %s:%d  \t-> belongs to `%s`\n", file, line, bestNode.Name)
					startNodes = append(startNodes, bestNode.ID)
				} else {
					fmt.Printf("   - %s:%d  \t-> (No function found, likely global/import)\n", file, line)
				}
			}
		}

		fmt.Printf("\n🔗  **BLAST RADIUS (Dependencies from Specific Changes)**:\n")

		// Setup Tabwriter
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "MODIFIED FUNCTION\tRELATION\tDOWNSTREAM IMPACT\tSEVERITY")
		fmt.Fprintln(w, "-----------------\t--------\t-----------------\t--------")

		riskCount := 0
		var changedNodeID string
		var topRiskLevel string

		// 3. TRAVERSE FROM SURGICAL START NODES
		for _, startID := range startNodes {
			for _, e := range g.Edges {
				if e.SourceID != startID {
					continue
				}

				t := e.TargetID
				risk := "LOW"

				// HEURISTIC RULES on the TARGET
				if strings.Contains(t, "sql.") || strings.Contains(t, "db.") {
					risk = "HIGH 🔴"
				} else if strings.Contains(t, "http.") || strings.Contains(t, "net.") {
					risk = "MEDIUM 🟡"
				} else if strings.Contains(t, "os.") || strings.Contains(t, "io.") {
					risk = "MEDIUM 🟡"
				} else if strings.Contains(t, "panic") || strings.Contains(t, "unsafe") {
					if strings.Contains(e.SourceID, "_test.go") {
						risk = "LOW"
					} else if strings.Contains(t, "invariant") {
						risk = "LOW"
					} else {
						risk = "CRITICAL 🚨"
					}
				}

				if risk != "LOW" {
					dispSource := shorten(startID)
					dispTarget := strings.Replace(t, "UNKNOWN:", "", 1)

					fmt.Fprintf(w, "%s\t-->\t%s\t%s\n", dispSource, dispTarget, risk)
					riskCount++

					if changedNodeID == "" || strings.Contains(risk, "CRITICAL") {
						changedNodeID = startID
						topRiskLevel = risk
					}
					if riskCount >= 10 {
						break
					}
				}
			}
			if riskCount >= 10 {
				break
			}
		}

		if riskCount == 0 {
			fmt.Fprintln(w, "No downstream risks triggered by these specific lines.")
		}
		w.Flush()

		fmt.Printf("\n%s\n", strings.Repeat("-", 60))
		fmt.Printf("📊  **GENERATED SUMMARY (Rule-Based)**:\n") // Renamed for honesty
		if riskCount > 0 {
			fmt.Printf("   \"Analysis detected %d risky dependencies.\n", riskCount)
			if changedNodeID != "" {
				fmt.Printf("    Primary concern is %s which triggers a %s risk.\n", shorten(changedNodeID), strings.TrimSpace(topRiskLevel))
				fmt.Printf("    See impact_report.html for the full blast radius.\"\n")
			}
		} else {
			fmt.Printf("   \"No obvious infrastructure or stability risks detected.\n")
			fmt.Printf("    Change appears safe based on heuristic rules.\"\n")
		}
		fmt.Printf("%s\n", strings.Repeat("=", 60))

		fmt.Println("\nGenerating Visual Artifacts...")
		if err := report.GenerateJSON(g, "impact_report.json"); err != nil {
			fmt.Printf("Error generating metrics: %v\n", err)
		}

		// Pass specific "Changed Node" ID to the HTML generator for highlighting
		if err := report.GenerateHTML(g, "impact_report.html", changedNodeID); err != nil {
			fmt.Printf("Error generating artifact: %v\n", err)
		} else {
			fmt.Printf("✅ Risk Visualization: impact_report.html\n")
		}
	},
}

func getChangedLinesFromGit(rootDir, commitHash string) (map[string][]int, error) {
	// 1. Run git diff
	// -U0 = Zero context (we only want changed lines)
	cmd := exec.Command("git", "diff", "-U0", commitHash+"~1", commitHash)
	cmd.Dir = rootDir
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git command failed: %w", err)
	}

	changes := make(map[string][]int)
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	var currentFile string

	// Regex for hunk header: @@ -10,0 +35,2 @@
	// We capture the "New Start Line" (+35)
	hunkRegex := regexp.MustCompile(`@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "diff --git") {
			continue
		}

		if strings.HasPrefix(line, "+++ b/") {
			currentFile = strings.TrimPrefix(line, "+++ b/")
			// Fix path separators for Windows if needed, though Git usually outputs forward slash
			currentFile = filepath.FromSlash(currentFile)
			continue
		}

		if strings.HasPrefix(line, "@@") {
			matches := hunkRegex.FindStringSubmatch(line)
			if len(matches) > 1 {
				startLine, _ := strconv.Atoi(matches[1])
				// For MVP, we just take the Start Line.
				// In reality, we should add range (StartLine to StartLine+Len)
				changes[currentFile] = append(changes[currentFile], startLine)
			}
		}
	}

	return changes, nil
}

func init() {
	rootCmd.Flags().String("diff", "", "Commit hash to analyze (simulates PR)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
