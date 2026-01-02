# Contributing to PR Impact Analyzer

Thank you for your interest in contributing!

## Development Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/YOUR-ORG/pr-impact-analyzer
   cd pr-impact-analyzer
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Build:**
   ```bash
   go build -o pr-impact-analyzer cmd/cli/main.go
   ```

4. **Run tests:**
   ```bash
   go test ./...
   ```

## Project Structure

```
pr-impact-analyzer/
├── cmd/cli/           # CLI entry point
├── internal/
│   ├── context/       # Project context detection & call flow analysis
│   ├── llm/          # LLM client implementations (OpenAI, Anthropic, Gemini)
│   └── report/       # Output formatting
├── docs/             # Documentation
└── README.md         # Main documentation
```

## Adding a New LLM Provider

1. Add client implementation in `internal/llm/client.go`
2. Implement the `Client` interface:
   ```go
   type Client interface {
       Analyze(diff string, fileContexts map[string]string, projectContext string) (string, error)
   }
   ```
3. Update `NewClient` factory function
4. Add documentation to README.md

## Code Style

- Follow standard Go conventions
- Run `go fmt` before committing
- Add comments for exported functions
- Keep functions focused and testable

## Submitting Changes

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Questions?

Open an issue or start a discussion!
