package context

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ProjectContext represents the inferred context about a project
type ProjectContext struct {
	Description   string
	ProjectType   string
	HasDatabase   bool
	HasAPI        bool
	HasHTTPServer bool
	Language      string
}

// ExtractProjectContext builds a comprehensive understanding of the project
func ExtractProjectContext(repoPath string) string {
	var builder strings.Builder

	// Layer 1: README (human description)
	readme := readREADME(repoPath)
	if readme != "" {
		builder.WriteString("PROJECT DESCRIPTION:\n")
		builder.WriteString(readme)
		builder.WriteString("\n\n")
	}

	// Layer 2: Technical Profile (always include)
	builder.WriteString("TECHNICAL PROFILE:\n")

	// Detect project type
	projectType := detectProjectType(repoPath)
	builder.WriteString(fmt.Sprintf("- Type: %s\n", projectType))

	// Detect language
	language := detectLanguage(repoPath)
	if language != "" {
		builder.WriteString(fmt.Sprintf("- Primary Language: %s\n", language))
	}

	// Detect capabilities
	hasDB := detectDatabase(repoPath)
	builder.WriteString(fmt.Sprintf("- Has Database: %v\n", hasDB))

	hasAPI := detectAPI(repoPath)
	builder.WriteString(fmt.Sprintf("- Has API Endpoints: %v\n", hasAPI))

	hasHTTP := detectHTTPServer(repoPath)
	builder.WriteString(fmt.Sprintf("- Has HTTP Server: %v\n", hasHTTP))

	return builder.String()
}

// readREADME extracts the first few paragraphs from README
func readREADME(repoPath string) string {
	readmeFiles := []string{
		"README.md", "README.MD", "readme.md",
		"README.txt", "README",
		"docs/README.md",
	}

	for _, filename := range readmeFiles {
		path := filepath.Join(repoPath, filename)
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		// Extract first 500 words
		text := string(content)
		words := strings.Fields(text)
		if len(words) > 500 {
			words = words[:500]
		}

		return strings.Join(words, " ")
	}

	return ""
}

// detectProjectType infers project type from directory structure
func detectProjectType(repoPath string) string {
	patterns := map[string]string{
		"cmd/":            "CLI Application",
		"api/":            "API Service",
		"src/components/": "Frontend Application",
		"lambda/":         "Serverless Functions",
		"terraform/":      "Infrastructure as Code",
		"k8s/":            "Kubernetes Application",
		"migrations/":     "Database Application",
	}

	for pattern, projectType := range patterns {
		if pathExists(filepath.Join(repoPath, pattern)) {
			return projectType
		}
	}

	return "Unknown"
}

// detectLanguage detects primary programming language
func detectLanguage(repoPath string) string {
	// Check for language-specific files
	if pathExists(filepath.Join(repoPath, "go.mod")) {
		return "Go"
	}
	if pathExists(filepath.Join(repoPath, "package.json")) {
		return "JavaScript/TypeScript"
	}
	if pathExists(filepath.Join(repoPath, "requirements.txt")) || pathExists(filepath.Join(repoPath, "setup.py")) {
		return "Python"
	}
	if pathExists(filepath.Join(repoPath, "Cargo.toml")) {
		return "Rust"
	}
	if pathExists(filepath.Join(repoPath, "pom.xml")) || pathExists(filepath.Join(repoPath, "build.gradle")) {
		return "Java"
	}

	return "Unknown"
}

// detectDatabase checks for database usage
func detectDatabase(repoPath string) bool {
	// Check for migration directories
	if pathExists(filepath.Join(repoPath, "migrations")) ||
		pathExists(filepath.Join(repoPath, "db/migrations")) {
		return true
	}

	// Check for ORM configs
	if pathExists(filepath.Join(repoPath, "models")) ||
		pathExists(filepath.Join(repoPath, "entities")) {
		return true
	}

	// Check go.mod for database drivers
	goMod := filepath.Join(repoPath, "go.mod")
	if content, err := os.ReadFile(goMod); err == nil {
		text := string(content)
		dbDrivers := []string{"database/sql", "gorm.io", "mongo", "postgres", "mysql"}
		for _, driver := range dbDrivers {
			if strings.Contains(text, driver) {
				return true
			}
		}
	}

	// Check package.json for database libraries
	pkgJSON := filepath.Join(repoPath, "package.json")
	if content, err := os.ReadFile(pkgJSON); err == nil {
		text := string(content)
		dbLibs := []string{"mongoose", "sequelize", "typeorm", "prisma", "pg", "mysql2"}
		for _, lib := range dbLibs {
			if strings.Contains(text, lib) {
				return true
			}
		}
	}

	return false
}

// detectAPI checks for API endpoints
func detectAPI(repoPath string) bool {
	// Check for API directories
	if pathExists(filepath.Join(repoPath, "api")) ||
		pathExists(filepath.Join(repoPath, "routes")) ||
		pathExists(filepath.Join(repoPath, "controllers")) ||
		pathExists(filepath.Join(repoPath, "handlers")) {
		return true
	}

	// Check for OpenAPI/Swagger specs
	if pathExists(filepath.Join(repoPath, "openapi.yaml")) ||
		pathExists(filepath.Join(repoPath, "swagger.yaml")) {
		return true
	}

	return false
}

// detectHTTPServer checks for HTTP server usage
func detectHTTPServer(repoPath string) bool {
	// Check go.mod for HTTP frameworks
	goMod := filepath.Join(repoPath, "go.mod")
	if content, err := os.ReadFile(goMod); err == nil {
		text := string(content)
		frameworks := []string{"net/http", "gin-gonic", "echo", "fiber", "chi"}
		for _, fw := range frameworks {
			if strings.Contains(text, fw) {
				return true
			}
		}
	}

	// Check package.json for web frameworks
	pkgJSON := filepath.Join(repoPath, "package.json")
	if content, err := os.ReadFile(pkgJSON); err == nil {
		text := string(content)
		frameworks := []string{"express", "koa", "fastify", "hapi"}
		for _, fw := range frameworks {
			if strings.Contains(text, fw) {
				return true
			}
		}
	}

	return false
}

// pathExists checks if a path exists
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
