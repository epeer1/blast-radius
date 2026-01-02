# Blast Radius

An AI-powered code analysis tool that evaluates Pull Request changes for risk, impact, and architectural concerns.

## Features

- **Universal Language Support**: Works with any programming language (Go, Python, JavaScript, Rust, C++, etc.)
- **Multi-Provider AI**: Supports OpenAI, Anthropic (Claude), and local models via Ollama
- **Git Integration**: Analyzes specific commits or PR diffs
- **CI/CD Ready**: Designed to run in GitHub Actions, GitLab CI, or any pipeline

## Installation

```bash
# Clone the repository
git clone https://github.com/your-org/blast-radius.git
cd blast-radius

# Build the binary
go build -o blast-radius cmd/cli/main.go
```

## Quick Start

```bash
# Analyze a commit using OpenAI
export OPENAI_API_KEY="sk-..."
./blast-radius . --diff HEAD --api-key $OPENAI_API_KEY

# Use Claude (recommended for code analysis)
export ANTHROPIC_API_KEY="sk-ant-..."
./blast-radius . --diff HEAD --provider anthropic --api-key $ANTHROPIC_API_KEY

# Use local Ollama (privacy-first)
./blast-radius . --diff HEAD --provider ollama --api-url http://localhost:11434
```

## Supported Providers

### 1. OpenAI (GPT-4)

**Best For**: General-purpose analysis, fast responses.

**Recommended Models**:
- `gpt-4o` (Best balance of speed and quality)
- `gpt-4-turbo` (Cheaper, still very good)

**Example**:
```bash
./blast-radius . \
  --diff abc123 \
  --provider openai \
  --model gpt-4o \
  --api-key $OPENAI_API_KEY
```

**Model Documentation:**
- 📚 [OpenAI Models](https://platform.openai.com/docs/models) - `gpt-4o`, `gpt-4-turbo`, `gpt-3.5-turbo`
- 📚 [Anthropic Models](https://docs.anthropic.com/en/docs/about-claude/models) - `claude-3-5-sonnet`, `claude-3-opus`
- 📚 [Google Gemini Models](https://ai.google.dev/gemini-api/docs/models/gemini) - `gemini-2.0-flash-exp`, `gemini-1.5-pro`
- 📚 [Ollama Models](https://ollama.com/library) - `qwen2.5-coder:32b`, `deepseek-coder-v2`, `llama3.1:70b`

**Azure OpenAI**:
```bash
./blast-radius . \
  --diff abc123 \
  --provider openai \
  --model gpt-4o \
  --api-key $AZURE_OPENAI_KEY \
  --api-url https://your-instance.openai.azure.com/openai/deployments/gpt-4o
```

### 2. Anthropic (Claude) ⭐ **RECOMMENDED**

**Best For**: Deep code understanding, security analysis, architectural review.

**Recommended Models**:
- `claude-3-5-sonnet-20240620` (Best for code, default)
- `claude-3-opus-20240229` (Most powerful, slower)

**Example**:
```bash
export ANTHROPIC_API_KEY="sk-ant-..."
./blast-radius . \
  --diff abc123 \
  --provider anthropic \
  --api-key $ANTHROPIC_API_KEY
```

**Why Claude?**
- Superior code comprehension
- Better at detecting subtle bugs
- Excellent at explaining architectural risks

### 3. Google Gemini

**Best For**: Long context windows, multimodal analysis, Google Cloud integration.

**Recommended Models**:
- `gemini-1.5-pro` (Best for code, 1M token context, default)
- `gemini-1.5-flash` (Faster, cheaper, still very good)

**Example**:
```bash
export GEMINI_API_KEY="AIza..."
./blast-radius . \
  --diff abc123 \
  --provider gemini \
  --api-key $GEMINI_API_KEY
```

**Why Gemini?**
- Massive context window (1M tokens = entire codebase)
- Excellent at cross-file analysis
- Free tier available via Google AI Studio

**Get API Key**: https://aistudio.google.com/app/apikey

### 4. Ollama (Local Models)

**Best For**: Privacy-sensitive environments, air-gapped systems, cost-free operation.

**Recommended Models**:
- `llama3.1:70b` (Best quality)
- `codellama:34b` (Code-specialized)
- `mistral:latest` (Fast, good balance)

**Setup**:
```bash
# Install Ollama
curl -fsSL https://ollama.com/install.sh | sh

# Pull a model
ollama pull llama3.1:70b

# Run the analyzer
./blast-radius . \
  --diff abc123 \
  --provider ollama \
  --model llama3.1:70b \
  --api-url http://localhost:11434
```

## CLI Flags

| Flag | Description | Default | Example |
|------|-------------|---------|---------|
| `--diff` | Commit hash to analyze | (required) | `abc123` or `HEAD` |
| `--provider` | AI provider | `openai` | `openai`, `anthropic`, `gemini`, `ollama` |
| `--model` | Override model name | (provider default) | `gpt-4o`, `claude-3-5-sonnet` |
| `--api-key` | API key for the provider | (required) | `sk-...` |
| `--api-url` | Custom API endpoint | (provider default) | `http://localhost:11434` |

## CI/CD Integration

### GitHub Actions

```yaml
name: PR Impact Analysis

on:
  pull_request:
    types: [opened, synchronize]

jobs:
  analyze:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
        with:
          fetch-depth: 0  # Full history for diff

      - name: Download Analyzer
        run: |
          curl -L -o blast-radius https://github.com/your-org/blast-radius/releases/latest/download/blast-radius-linux
          chmod +x blast-radius

      - name: Run Analysis
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          ./blast-radius . \
            --diff ${{ github.event.pull_request.head.sha }} \
            --provider anthropic \
            --api-key $ANTHROPIC_API_KEY > analysis.txt

      - name: Comment PR
        uses: actions/github-script@v6
        with:
          script: |
            const fs = require('fs');
            const analysis = fs.readFileSync('analysis.txt', 'utf8');
            github.rest.issues.createComment({
              issue_number: context.issue.number,
              owner: context.repo.owner,
              repo: context.repo.repo,
              body: `## 🧠 AI Impact Analysis\n\n${analysis}`
            });
```

### GitLab CI

```yaml
analyze:
  stage: test
  script:
    - curl -L -o blast-radius https://your-releases/blast-radius
    - chmod +x blast-radius
    - ./blast-radius . --diff $CI_COMMIT_SHA --provider anthropic --api-key $ANTHROPIC_API_KEY
  only:
    - merge_requests
```

## Privacy & Security

### Data Handling

- **Local Execution**: The tool runs in your CI environment. No code is sent to our servers.
- **Direct API Calls**: Your code is sent directly to the AI provider you choose (OpenAI, Anthropic, or local Ollama).
- **No Logging**: We do not log, store, or have access to your code or API keys.

### Recommended for Sensitive Code

1. **Use Ollama**: Run models locally. Zero data leaves your infrastructure.
2. **Use Azure OpenAI**: Enterprise-grade privacy with Microsoft's compliance guarantees.
3. **Use Anthropic**: Strong privacy policies, GDPR/SOC2 compliant.

## Model Recommendations by Use Case

| Use Case | Provider | Model | Why |
|----------|----------|-------|-----|
| **Best Overall** | Anthropic | `claude-3-5-sonnet` | Superior code understanding |
| **Fastest** | OpenAI | `gpt-4o` | Low latency, good quality |
| **Long Context** | Google | `gemini-1.5-pro` | 1M token window, entire codebase |
| **Privacy** | Ollama | `llama3.1:70b` | Runs locally, no external calls |
| **Cost-Effective** | OpenAI | `gpt-4-turbo` | Cheaper than GPT-4o |
| **Enterprise** | Azure OpenAI | `gpt-4o` | Compliance + control |

## Output Format

The tool returns a structured analysis:

```json
{
  "risk_level": "HIGH",
  "summary": "This change modifies the authentication middleware...",
  "impacted_features": ["Login Flow", "API Gateway", "Session Management"],
  "technical_details": "The change introduces a new JWT validation step..."
}
```

## Troubleshooting

### "API error 401"
- Check your API key is correct
- For Anthropic, ensure you're using `--provider anthropic`
- For Azure, verify the `--api-url` includes your deployment name

### "No changes detected"
- Ensure `--diff` points to a valid commit
- Check you're in a git repository
- Try `--diff HEAD~1` to analyze the last commit

### "Connection refused" (Ollama)
- Start Ollama: `ollama serve`
- Verify it's running: `curl http://localhost:11434`
- Pull the model: `ollama pull llama3.1`

## License

MIT License - See LICENSE file for details.

## Support

- **Issues**: https://github.com/your-org/blast-radius/issues
- **Docs**: https://docs.your-org.com/pr-analyzer
