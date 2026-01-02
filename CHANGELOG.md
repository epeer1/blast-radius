# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-01-02

### Added
- Multi-provider LLM support (OpenAI, Anthropic, Google Gemini, Ollama)
- Smart context extraction with call flow analysis
- Project context detection to prevent AI hallucinations
- Automatic chunking for large commits
- Structured JSON output with risk levels
- Cross-language support (Go, JavaScript, Python, Rust, Java, etc.)
- CI/CD integration examples (GitHub Actions, GitLab CI, Jenkins)
- Debug mode for troubleshooting
- Comprehensive README with usage examples

### Features
- **AI-Native Analysis**: No language-specific parsers, uses LLM for universal code understanding
- **Smart Context**: Extracts callers, callees, and full call flow
- **Project Awareness**: Detects project type (CLI, API, Frontend) to provide accurate analysis
- **Multi-Provider**: Switch between OpenAI, Anthropic, Gemini, or local Ollama
- **Privacy-Focused**: Send only relevant code context, supports local LLMs

[1.0.0]: https://github.com/YOUR-ORG/pr-impact-analyzer/releases/tag/v1.0.0
