#!/bin/bash
# Quick analysis script for Blast Radius
# Usage: ./analyze.sh <repo-path> <commit-hash>

REPO_PATH="${1}"
COMMIT="${2:-HEAD}"
PROVIDER="${3:-openai}"

# Check if API key is set
if [ "$PROVIDER" = "openai" ] && [ -z "$OPENAI_API_KEY" ]; then
    echo "❌ Error: OPENAI_API_KEY environment variable not set"
    echo ""
    echo "Set it with:"
    echo '  export OPENAI_API_KEY="sk-..."'
    exit 1
fi

if [ "$PROVIDER" = "anthropic" ] && [ -z "$ANTHROPIC_API_KEY" ]; then
    echo "❌ Error: ANTHROPIC_API_KEY environment variable not set"
    exit 1
fi

if [ "$PROVIDER" = "gemini" ] || [ "$PROVIDER" = "google" ] && [ -z "$GEMINI_API_KEY" ]; then
    echo "❌ Error: GEMINI_API_KEY environment variable not set"
    exit 1
fi

# Check if repo exists
if [ ! -d "$REPO_PATH" ]; then
    echo "❌ Error: Repository not found at: $REPO_PATH"
    exit 1
fi

# Get the API key based on provider
case "$PROVIDER" in
    openai)
        API_KEY="$OPENAI_API_KEY"
        ;;
    anthropic)
        API_KEY="$ANTHROPIC_API_KEY"
        ;;
    gemini|google)
        API_KEY="$GEMINI_API_KEY"
        ;;
    ollama)
        API_KEY=""
        ;;
    *)
        API_KEY="$OPENAI_API_KEY"
        ;;
esac

echo ""
echo "🎯 Blast Radius Analysis"
echo "========================"
echo "Repository: $REPO_PATH"
echo "Commit:     $COMMIT"
echo "Provider:   $PROVIDER"
echo ""

# Run the analysis
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BLAST_RADIUS="$SCRIPT_DIR/blast-radius"

if [ ! -f "$BLAST_RADIUS" ]; then
    echo "❌ Error: blast-radius binary not found"
    echo "Build it first with: go build -o blast-radius cmd/cli/main.go"
    exit 1
fi

"$BLAST_RADIUS" "$REPO_PATH" --diff "$COMMIT" --provider "$PROVIDER" --api-key "$API_KEY"
