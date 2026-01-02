#!/usr/bin/env pwsh
# Quick analysis script for Blast Radius
# Usage: ./analyze.ps1 <repo-path> <commit-hash>

param(
    [Parameter(Mandatory=$true)]
    [string]$RepoPath,
    
    [Parameter(Mandatory=$false)]
    [string]$Commit = "HEAD",
    
    [Parameter(Mandatory=$false)]
    [string]$Provider = "openai"
)

# Check if API key is set
if (-not $env:OPENAI_API_KEY -and $Provider -eq "openai") {
    Write-Host "❌ Error: OPENAI_API_KEY environment variable not set" -ForegroundColor Red
    Write-Host ""
    Write-Host "Set it with:" -ForegroundColor Yellow
    Write-Host '  $env:OPENAI_API_KEY = "sk-..."' -ForegroundColor Cyan
    exit 1
}

if (-not $env:ANTHROPIC_API_KEY -and $Provider -eq "anthropic") {
    Write-Host "❌ Error: ANTHROPIC_API_KEY environment variable not set" -ForegroundColor Red
    exit 1
}

if (-not $env:GEMINI_API_KEY -and ($Provider -eq "gemini" -or $Provider -eq "google")) {
    Write-Host "❌ Error: GEMINI_API_KEY environment variable not set" -ForegroundColor Red
    exit 1
}

# Check if repo exists
if (-not (Test-Path $RepoPath)) {
    Write-Host "❌ Error: Repository not found at: $RepoPath" -ForegroundColor Red
    exit 1
}

# Get the API key based on provider
$apiKey = switch ($Provider) {
    "openai" { $env:OPENAI_API_KEY }
    "anthropic" { $env:ANTHROPIC_API_KEY }
    "gemini" { $env:GEMINI_API_KEY }
    "google" { $env:GEMINI_API_KEY }
    "ollama" { "" }
    default { $env:OPENAI_API_KEY }
}

Write-Host ""
Write-Host "🎯 Blast Radius Analysis" -ForegroundColor Cyan
Write-Host "========================" -ForegroundColor Cyan
Write-Host "Repository: $RepoPath" -ForegroundColor White
Write-Host "Commit:     $Commit" -ForegroundColor White
Write-Host "Provider:   $Provider" -ForegroundColor White
Write-Host ""

# Run the analysis
$blastRadiusPath = Join-Path $PSScriptRoot "blast-radius.exe"

if (-not (Test-Path $blastRadiusPath)) {
    Write-Host "❌ Error: blast-radius.exe not found" -ForegroundColor Red
    Write-Host "Build it first with: go build -o blast-radius.exe cmd/cli/main.go" -ForegroundColor Yellow
    exit 1
}

& $blastRadiusPath $RepoPath --diff $Commit --provider $Provider --api-key $apiKey
