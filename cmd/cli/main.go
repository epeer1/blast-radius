package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"pr-impact-analyzer/internal/context"
	"pr-impact-analyzer/internal/llm"
	"pr-impact-analyzer/internal/report"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pr-impact-analyzer",
	Short: "Analyze Pull Requests using AI",
	Long:  `A decision-support tool that uses LLMs (OpenAI, Anthropic, or Ollama) to analyze code changes for impact and risk.`,
	Run: func(cmd *cobra.Command, args []string) {
		rootDir := "."
		if len(args) > 0 {
			rootDir = args[0]
		}

		diffHash, _ := cmd.Flags().GetString("diff")

		provider, _ := cmd.Flags().GetString("provider")
		model, _ := cmd.Flags().GetString("model")

		apiKey, _ := cmd.Flags().GetString("api-key")
		// Backwards compatibility
		if apiKey == "" {
			apiKey, _ = cmd.Flags().GetString("openai-key")
		}

		apiBase, _ := cmd.Flags().GetString("api-url") // Generic name
		if apiBase == "" {
			apiBase, _ = cmd.Flags().GetString("openai-base") // Backwards compat
		}

		// 1. Mandatory Key Check
		if apiKey == "" && provider != "ollama" { // Ollama might be local/no-auth
			fmt.Println("❌ Error: --api-key is required (except for local ollama).")
			fmt.Println("   You can use --api-key $OPENAI_KEY or --api-key $ANTHROPIC_KEY")
			os.Exit(1)
		}

		fmt.Printf("\n%s\n", strings.Repeat("=", 60))
		fmt.Printf("🧠  AI IMPACT AGENT\n")
		fmt.Printf("    Provider: %s\n", provider)
		if model != "" {
			fmt.Printf("    Model:    %s\n", model)
		}
		fmt.Printf("    Commit:   %s\n", diffHash)
		fmt.Printf("%s\n", strings.Repeat("=", 60))

		// 2. Get Changed Lines (File list)
		// We still use this helper to know WHICH files to read
		changedLines, err := getChangedLinesFromGit(rootDir, diffHash)
		if err != nil {
			fmt.Printf("Error getting diff: %v\n", err)
			return
		}

		if len(changedLines) == 0 {
			fmt.Println("No changes detected in the specified commit range.")
			return
		}

		// 3. Extract Project Context
		fmt.Println("📋  Analyzing Project Context...")
		projectContext := context.ExtractProjectContext(rootDir)

		// 4. Extract Smart Context (call flow)
		fmt.Println("📂  Extracting Call Flow Context...")
		flowContexts, err := context.ExtractFlowContext(rootDir, changedLines)
		if err != nil {
			fmt.Printf("⚠️  Could not extract flow context: %v\n", err)
			fmt.Println("   Falling back to simple diff analysis...")
		}

		// Format the flow context for AI
		smartContext := context.FormatFlowContext(flowContexts)

		// Debug output if requested
		debug, _ := cmd.Flags().GetBool("debug")
		if debug {
			fmt.Println("\n" + strings.Repeat("=", 60))
			fmt.Println("🐛 DEBUG: Context being sent to AI")
			fmt.Println(strings.Repeat("=", 60))
			fmt.Printf("Flow contexts found: %d\n", len(flowContexts))
			for i, fc := range flowContexts {
				fmt.Printf("\nFlow %d: %s\n", i+1, fc.ChangedFunction.Name)
				fmt.Printf("  File: %s:%d\n", fc.ChangedFunction.File, fc.ChangedFunction.StartLine)
				fmt.Printf("  Callers: %d\n", len(fc.Callers))
				for _, c := range fc.Callers {
					fmt.Printf("    - %s (%s:%d)\n", c.Name, c.File, c.StartLine)
				}
				fmt.Printf("  Callees: %d\n", len(fc.Callees))
				for _, c := range fc.Callees {
					fmt.Printf("    - %s (%s:%d)\n", c.Name, c.File, c.StartLine)
				}
			}
			fmt.Println("\n" + strings.Repeat("-", 60))
			fmt.Println("FULL CONTEXT BEING SENT:")
			fmt.Println(strings.Repeat("-", 60))
			fmt.Println(smartContext)
			fmt.Println(strings.Repeat("=", 60) + "\n")
		}

		// 4. Get Raw Diff String (for the LLM)
		diffCmd := exec.Command("git", "diff", "-U0", diffHash+"~1", diffHash)
		diffCmd.Dir = rootDir
		diffBytes, _ := diffCmd.Output()
		diffStr := string(diffBytes)

		// 5. Call LLM with smart context
		fmt.Println("📡  Sending to AI Analysis Engine...")

		client, err := llm.NewClient(provider, apiKey, model, apiBase)
		if err != nil {
			fmt.Printf("❌ Configuration Error: %v\n", err)
			os.Exit(1)
		}

		// Create a simple map for the chunking function
		contextMap := map[string]string{
			"flow_context": smartContext,
		}

		// Use chunked analysis
		analysis, err := llm.AnalyzeInChunks(client, diffStr, contextMap, projectContext, 40000)

		if err != nil {
			fmt.Printf("\n❌ FATAL: AI Analysis Failed: %v\n", err)
			os.Exit(1)
		}

		// 6. Print Result
		fmt.Printf("\n%s\n", strings.Repeat("=", 60))
		fmt.Println(report.FormatAIResponse(analysis))
		fmt.Printf("%s\n", strings.Repeat("=", 60))
	},
}

func getChangedLinesFromGit(rootDir, commitHash string) (map[string][]int, error) {
	// If no hash provided, return empty
	if commitHash == "" {
		return nil, fmt.Errorf("no commit hash provided")
	}

	// 1. Run git diff
	cmd := exec.Command("git", "diff", "-U0", commitHash+"~1", commitHash)
	cmd.Dir = rootDir
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git command failed: %w", err)
	}

	changes := make(map[string][]int)
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	var currentFile string
	hunkRegex := regexp.MustCompile(`@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "diff --git") {
			continue
		}

		if strings.HasPrefix(line, "+++ b/") {
			currentFile = strings.TrimPrefix(line, "+++ b/")
			currentFile = filepath.FromSlash(currentFile)
			continue
		}

		if strings.HasPrefix(line, "@@") {
			matches := hunkRegex.FindStringSubmatch(line)
			if len(matches) > 1 {
				startLine, _ := strconv.Atoi(matches[1])
				changes[currentFile] = append(changes[currentFile], startLine)
			}
		}
	}

	return changes, nil
}

func init() {
	rootCmd.Flags().String("diff", "", "Commit hash to analyze")

	// Identity
	rootCmd.Flags().String("provider", "openai", "AI Provider (openai, anthropic, gemini, ollama)")
	rootCmd.Flags().String("model", "", "Override Model Name (e.g. claude-3-5-sonnet, gpt-4o)")

	// Auth
	rootCmd.Flags().String("api-key", "", "API Key for the provider")
	rootCmd.Flags().String("api-url", "", "Custom API URL (e.g. localhost:11434)")

	// Legacy
	rootCmd.Flags().String("openai-key", "", "(Deprecated) Use --api-key")
	rootCmd.Flags().String("openai-base", "", "(Deprecated) Use --api-url")

	// Debug
	rootCmd.Flags().Bool("debug", false, "Print debug information (context sent to AI)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
