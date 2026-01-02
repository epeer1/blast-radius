# Quick Start Guide

Get started with PR Impact Analyzer in 5 minutes.

## Installation

### Option 1: Download Binary (Recommended)

**Linux/macOS:**
```bash
# Download latest release
wget https://github.com/YOUR-ORG/pr-impact-analyzer/releases/latest/download/pr-impact-analyzer-linux-amd64
chmod +x pr-impact-analyzer-linux-amd64
sudo mv pr-impact-analyzer-linux-amd64 /usr/local/bin/pr-impact-analyzer
```

**Windows:**
1. Download `pr-impact-analyzer-windows-amd64.exe` from [releases](https://github.com/YOUR-ORG/pr-impact-analyzer/releases)
2. Rename to `pr-impact-analyzer.exe`
3. Add to PATH

### Option 2: Build from Source

```bash
git clone https://github.com/YOUR-ORG/pr-impact-analyzer
cd pr-impact-analyzer
go build -o pr-impact-analyzer cmd/cli/main.go
```

## Get an API Key

Choose one provider:

- **OpenAI**: https://platform.openai.com/api-keys
- **Anthropic**: https://console.anthropic.com/
- **Google Gemini**: https://aistudio.google.com/app/apikey
- **Ollama** (local): No key needed

## First Analysis

```bash
# Set your API key
export OPENAI_API_KEY="sk-..."

# Analyze a commit
cd /path/to/your/repo
pr-impact-analyzer . --diff HEAD --api-key $OPENAI_API_KEY
```

## Example Output

```
🎯 RISK LEVEL: 🟡 MEDIUM

📝 EXECUTIVE SUMMARY:
Authentication middleware modified to use new JWT library, affects all API endpoints

🔧 CODE CHANGES:
1. api/middleware/auth.go:45 in ValidateToken()
   What: Replaced jwt-go library with golang-jwt/jwt/v5
   Why:  Breaking change: token validation algorithm changed

⚠️  IMPACTED SYSTEMS:
   • API Gateway
     Impact: All authenticated endpoints will reject existing tokens
     Risk:   Immediate production outage if deployed without coordinated update

💡 RECOMMENDATIONS:
   1. Deploy backend + frontend simultaneously
   2. Force re-login for all users
   3. Add backward compatibility layer for 24h grace period
```

## Next Steps

- [CI/CD Integration](docs/CI_INTEGRATION.md)
- [Full Documentation](README.md)
- [Contributing](CONTRIBUTING.md)
