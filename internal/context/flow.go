package context

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// FlowContext represents the call flow for a changed function
type FlowContext struct {
	ChangedFunction FunctionInfo
	Callers         []FunctionInfo
	Callees         []FunctionInfo
}

// FunctionInfo represents a function and its location
type FunctionInfo struct {
	File      string
	Name      string
	StartLine int
	EndLine   int
	Body      string
}

// ExtractFlowContext finds the call graph for changed lines
func ExtractFlowContext(repoPath string, changedFiles map[string][]int) ([]FlowContext, error) {
	var contexts []FlowContext

	for file, lines := range changedFiles {
		fullPath := filepath.Join(repoPath, file)

		// Read file content
		content, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}

		fileContent := string(content)
		fileLines := strings.Split(fileContent, "\n")

		// For each changed line, find the containing function
		for _, lineNum := range lines {
			funcInfo := findContainingFunction(fileLines, lineNum, file)
			if funcInfo == nil {
				continue
			}

			// Find callers using git grep
			callers := findCallers(repoPath, funcInfo.Name, file)

			// Find callees by parsing the function body
			callees := findCallees(repoPath, funcInfo.Body)

			contexts = append(contexts, FlowContext{
				ChangedFunction: *funcInfo,
				Callers:         callers,
				Callees:         callees,
			})
		}
	}

	return contexts, nil
}

// findContainingFunction finds which function contains the given line
func findContainingFunction(lines []string, lineNum int, filename string) *FunctionInfo {
	if lineNum < 1 || lineNum > len(lines) {
		return nil
	}

	// Regex patterns for function definitions (multi-language)
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`^\s*func\s+(\w+)`),                                             // Go
		regexp.MustCompile(`^\s*function\s+(\w+)`),                                         // JavaScript
		regexp.MustCompile(`^\s*(?:public|private|protected)?\s*(?:static\s+)?(\w+)\s*\(`), // Java/C#
		regexp.MustCompile(`^\s*def\s+(\w+)`),                                              // Python
		regexp.MustCompile(`^\s*fn\s+(\w+)`),                                               // Rust
		regexp.MustCompile(`^\s*(?:async\s+)?(?:function\s+)?(\w+)\s*=\s*(?:async\s*)?\(`), // Arrow functions
	}

	// Search backwards from changed line to find function start
	var funcName string
	var startLine int

	for i := lineNum - 1; i >= 0; i-- {
		line := lines[i]

		for _, pattern := range patterns {
			if matches := pattern.FindStringSubmatch(line); matches != nil {
				funcName = matches[1]
				startLine = i + 1
				break
			}
		}

		if funcName != "" {
			break
		}

		// Stop at previous function or class boundary
		if strings.Contains(line, "func ") || strings.Contains(line, "class ") {
			break
		}
	}

	if funcName == "" {
		return nil
	}

	// Find function end (simple heuristic: matching braces or next function)
	endLine := findFunctionEnd(lines, startLine)

	// Extract function body
	body := strings.Join(lines[startLine-1:endLine], "\n")

	return &FunctionInfo{
		File:      filename,
		Name:      funcName,
		StartLine: startLine,
		EndLine:   endLine,
		Body:      body,
	}
}

// findFunctionEnd finds where a function ends
func findFunctionEnd(lines []string, startLine int) int {
	braceCount := 0
	inFunction := false

	for i := startLine - 1; i < len(lines); i++ {
		line := lines[i]

		for _, char := range line {
			if char == '{' {
				braceCount++
				inFunction = true
			} else if char == '}' {
				braceCount--
				if inFunction && braceCount == 0 {
					return i + 1
				}
			}
		}
	}

	// Fallback: return next 50 lines
	if startLine+50 < len(lines) {
		return startLine + 50
	}
	return len(lines)
}

// findCallers uses git grep to find who calls this function
func findCallers(repoPath, funcName string, excludeFile string) []FunctionInfo {
	// Run git grep to find all references
	cmd := exec.Command("git", "grep", "-n", funcName)
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	var callers []FunctionInfo
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	// Pattern: filename:linenum:content
	linePattern := regexp.MustCompile(`^([^:]+):(\d+):(.+)$`)

	for scanner.Scan() {
		line := scanner.Text()
		matches := linePattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		file := matches[1]
		lineNumStr := matches[2]
		content := matches[3]

		// Skip the file where function is defined
		if file == excludeFile {
			continue
		}

		// Filter out comments and strings
		if isCommentOrString(content) {
			continue
		}

		// Check if this is an actual call (has parentheses)
		if !strings.Contains(content, funcName+"(") {
			continue
		}

		// Read the file and extract the calling function
		lineNum := 0
		fmt.Sscanf(lineNumStr, "%d", &lineNum)

		fullPath := filepath.Join(repoPath, file)
		fileContent, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}

		lines := strings.Split(string(fileContent), "\n")
		callerFunc := findContainingFunction(lines, lineNum, file)
		if callerFunc != nil {
			callers = append(callers, *callerFunc)
		}

		// Limit to top 5 callers
		if len(callers) >= 5 {
			break
		}
	}

	return callers
}

// findCallees finds what functions this function calls
func findCallees(repoPath, functionBody string) []FunctionInfo {
	// Extract function calls from body (simple regex)
	callPattern := regexp.MustCompile(`(\w+)\s*\(`)
	matches := callPattern.FindAllStringSubmatch(functionBody, -1)

	var callees []FunctionInfo
	seen := make(map[string]bool)

	for _, match := range matches {
		funcName := match[1]

		// Skip common keywords
		if isKeyword(funcName) || seen[funcName] {
			continue
		}
		seen[funcName] = true

		// Find this function in the repo
		cmd := exec.Command("git", "grep", "-n", "func "+funcName)
		cmd.Dir = repoPath
		output, err := cmd.Output()
		if err != nil {
			continue
		}

		// Parse first result
		scanner := bufio.NewScanner(strings.NewReader(string(output)))
		if scanner.Scan() {
			line := scanner.Text()
			parts := strings.SplitN(line, ":", 3)
			if len(parts) >= 3 {
				file := parts[0]
				lineNum := 0
				fmt.Sscanf(parts[1], "%d", &lineNum)

				fullPath := filepath.Join(repoPath, file)
				fileContent, err := os.ReadFile(fullPath)
				if err != nil {
					continue
				}

				lines := strings.Split(string(fileContent), "\n")
				calleeFunc := findContainingFunction(lines, lineNum, file)
				if calleeFunc != nil {
					callees = append(callees, *calleeFunc)
				}
			}
		}

		// Limit to top 5 callees
		if len(callees) >= 5 {
			break
		}
	}

	return callees
}

// isCommentOrString checks if a line is a comment or string
func isCommentOrString(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "//") ||
		strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "/*") ||
		strings.HasPrefix(trimmed, "*") ||
		strings.Contains(line, `"`) && strings.Count(line, `"`) >= 2
}

// isKeyword checks if a name is a language keyword
func isKeyword(name string) bool {
	keywords := map[string]bool{
		"if": true, "for": true, "while": true, "return": true,
		"new": true, "delete": true, "import": true, "export": true,
		"class": true, "interface": true, "struct": true,
		"len": true, "append": true, "make": true, "print": true,
	}
	return keywords[name]
}

// FormatFlowContext formats the flow context for AI consumption
func FormatFlowContext(contexts []FlowContext) string {
	var builder strings.Builder

	for i, ctx := range contexts {
		builder.WriteString(fmt.Sprintf("\n=== FLOW %d: %s ===\n\n", i+1, ctx.ChangedFunction.Name))

		// Callers
		if len(ctx.Callers) > 0 {
			builder.WriteString("📞 WHO CALLS THIS:\n")
			for _, caller := range ctx.Callers {
				builder.WriteString(fmt.Sprintf("\n--- %s (%s:%d) ---\n", caller.Name, caller.File, caller.StartLine))
				builder.WriteString(caller.Body)
				builder.WriteString("\n")
			}
		}

		// Changed function
		builder.WriteString(fmt.Sprintf("\n🔧 CHANGED FUNCTION (%s:%d):\n", ctx.ChangedFunction.File, ctx.ChangedFunction.StartLine))
		builder.WriteString(ctx.ChangedFunction.Body)
		builder.WriteString("\n")

		// Callees
		if len(ctx.Callees) > 0 {
			builder.WriteString("\n📤 WHAT THIS CALLS:\n")
			for _, callee := range ctx.Callees {
				builder.WriteString(fmt.Sprintf("\n--- %s (%s:%d) ---\n", callee.Name, callee.File, callee.StartLine))
				builder.WriteString(callee.Body)
				builder.WriteString("\n")
			}
		}
	}

	return builder.String()
}
