package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client defines the interface for an AI provider
type Client interface {
	Analyze(diff string, fileContexts map[string]string, projectContext string) (string, error)
}

// AnalyzeInChunks splits large contexts into multiple API calls
func AnalyzeInChunks(client Client, diff string, fileContexts map[string]string, projectContext string, maxChunkSize int) (string, error) {
	// If small enough, just do one call
	totalSize := len(diff)
	for _, content := range fileContexts {
		totalSize += len(content)
	}

	if totalSize < maxChunkSize {
		return client.Analyze(diff, fileContexts, projectContext)
	}

	// Split into chunks
	var chunks []map[string]string
	currentChunk := make(map[string]string)
	currentSize := len(diff) // Diff goes in every chunk

	for file, content := range fileContexts {
		if currentSize+len(content) > maxChunkSize && len(currentChunk) > 0 {
			// Start new chunk
			chunks = append(chunks, currentChunk)
			currentChunk = make(map[string]string)
			currentSize = len(diff)
		}
		currentChunk[file] = content
		currentSize += len(content)
	}
	if len(currentChunk) > 0 {
		chunks = append(chunks, currentChunk)
	}

	// Analyze each chunk
	var results []string
	for i, chunk := range chunks {
		fmt.Printf("   📦 Analyzing chunk %d/%d (%d files)...\n", i+1, len(chunks), len(chunk))
		result, err := client.Analyze(diff, chunk, projectContext)
		if err != nil {
			return "", fmt.Errorf("chunk %d failed: %w", i+1, err)
		}
		results = append(results, result)
	}

	// Combine results
	if len(results) == 1 {
		return results[0], nil
	}

	var combined strings.Builder
	combined.WriteString("## Combined Analysis (from multiple chunks)\n\n")
	for i, result := range results {
		combined.WriteString(fmt.Sprintf("### Chunk %d Analysis:\n%s\n\n", i+1, result))
	}

	return combined.String(), nil
}

// Factory to create the right client
func NewClient(provider, apiKey, model, baseURL string) (Client, error) {
	switch strings.ToLower(provider) {
	case "anthropic", "claude":
		return NewAnthropicClient(apiKey, model, baseURL), nil
	case "gemini", "google":
		return NewGeminiClient(apiKey, model, baseURL), nil
	case "openai", "azure", "":
		return NewOpenAIClient(apiKey, model, baseURL), nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
}

// =========================================================================================
// OPENAI CLIENT
// =========================================================================================

type OpenAIClient struct {
	ApiKey string
	Model  string
	URL    string
}

func NewOpenAIClient(apiKey, model, baseURL string) *OpenAIClient {
	if model == "" {
		model = "gpt-4-turbo"
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	baseURL = strings.TrimSuffix(baseURL, "/")

	return &OpenAIClient{
		ApiKey: apiKey,
		Model:  model,
		URL:    baseURL + "/chat/completions",
	}
}

type openAIChatRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIChatResponse struct {
	Choices []struct {
		Message openAIMessage `json:"message"`
	} `json:"choices"`
}

func (c *OpenAIClient) Analyze(diff string, fileContexts map[string]string, projectContext string) (string, error) {
	prompt := constructPrompt(diff, fileContexts, projectContext)

	reqBody := openAIChatRequest{
		Model: c.Model,
		Messages: []openAIMessage{
			{Role: "system", Content: "You are a Senior Principal Engineer. Analyze code changes for stability, security, and architectural regression risks."},
			{Role: "user", Content: prompt},
		},
	}

	jsonBody, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", c.URL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.ApiKey)

	return makeHTTPCall(req)
}

// =========================================================================================
// ANTHROPIC CLIENT
// =========================================================================================

type AnthropicClient struct {
	ApiKey string
	Model  string
	URL    string
}

func NewAnthropicClient(apiKey, model, baseURL string) *AnthropicClient {
	if model == "" {
		model = "claude-3-5-sonnet-20240620"
	}
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}
	baseURL = strings.TrimSuffix(baseURL, "/")

	return &AnthropicClient{
		ApiKey: apiKey,
		Model:  model,
		URL:    baseURL + "/messages",
	}
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	Messages  []anthropicMessage `json:"messages"`
	System    string             `json:"system,omitempty"`
}

type anthropicMessage struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

type anthropicResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *AnthropicClient) Analyze(diff string, fileContexts map[string]string, projectContext string) (string, error) {
	prompt := constructPrompt(diff, fileContexts, projectContext)

	reqBody := anthropicRequest{
		Model:     c.Model,
		MaxTokens: 4096,
		System:    "You are a Senior Principal Engineer. Analyze code changes for stability, security, and architectural regression risks.",
		Messages: []anthropicMessage{
			{Role: "user", Content: prompt},
		},
	}

	jsonBody, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", c.URL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.ApiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	// Call logic specifically for Anthropic response parsing
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Error != nil {
		return "", fmt.Errorf("Anthropic Error: %s", result.Error.Message)
	}

	if len(result.Content) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	// Combine text blocks
	var fullText strings.Builder
	for _, block := range result.Content {
		if block.Type == "text" {
			fullText.WriteString(block.Text)
		}
	}
	return fullText.String(), nil
}

// =========================================================================================
// GEMINI CLIENT
// =========================================================================================

type GeminiClient struct {
	ApiKey string
	Model  string
	URL    string
}

func NewGeminiClient(apiKey, model, baseURL string) *GeminiClient {
	if model == "" {
		model = "gemini-1.5-pro"
	}
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com/v1beta"
	}
	baseURL = strings.TrimSuffix(baseURL, "/")

	return &GeminiClient{
		ApiKey: apiKey,
		Model:  model,
		URL:    fmt.Sprintf("%s/models/%s:generateContent", baseURL, model),
	}
}

type geminiRequest struct {
	Contents          []geminiContent `json:"contents"`
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *GeminiClient) Analyze(diff string, fileContexts map[string]string, projectContext string) (string, error) {
	prompt := constructPrompt(diff, fileContexts, projectContext)

	reqBody := geminiRequest{
		SystemInstruction: &geminiContent{
			Parts: []geminiPart{
				{Text: "You are a Senior Principal Engineer. Analyze code changes for stability, security, and architectural regression risks."},
			},
		},
		Contents: []geminiContent{
			{
				Role: "user",
				Parts: []geminiPart{
					{Text: prompt},
				},
			},
		},
	}

	jsonBody, _ := json.Marshal(reqBody)

	// Gemini uses API key as query param
	fullURL := fmt.Sprintf("%s?key=%s", c.URL, c.ApiKey)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	// Call logic specifically for Gemini response parsing
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Error != nil {
		return "", fmt.Errorf("Gemini Error: %s", result.Error.Message)
	}

	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	// Combine text parts
	var fullText strings.Builder
	for _, part := range result.Candidates[0].Content.Parts {
		fullText.WriteString(part.Text)
	}
	return fullText.String(), nil
}

// =========================================================================================
// SHARED UTILS
// =========================================================================================

func constructPrompt(diff string, fileContexts map[string]string, projectContext string) string {
	var contextBuilder bytes.Buffer

	// System instruction with JSON schema
	contextBuilder.WriteString(`You are a Senior Principal Engineer performing a code review for a Pull Request.

Your task is to analyze the code changes and provide a PRECISE, ACTIONABLE risk assessment for engineering managers.

CRITICAL REQUIREMENTS:
1. ALWAYS reference specific files and line numbers
2. ALWAYS explain WHAT changed, WHERE it changed, and WHY it matters
3. Focus on BUSINESS IMPACT, not just technical details
4. Be SPECIFIC - vague statements like "might affect performance" are useless
5. UNDERSTAND THE PROJECT TYPE - Don't assume it's a web service if it's a CLI tool!

`)

	// Add project context
	if projectContext != "" {
		contextBuilder.WriteString("=== PROJECT CONTEXT ===\n")
		contextBuilder.WriteString(projectContext)
		contextBuilder.WriteString("\n")
		contextBuilder.WriteString(`
⚠️  CRITICAL INSTRUCTION ⚠️
Based on the TECHNICAL PROFILE above:
- If "Has Database: false" → DO NOT mention database impacts
- If "Has API Endpoints: false" → DO NOT mention API Gateway or REST endpoints
- If "Has HTTP Server: false" → DO NOT mention web server requests or HTTP traffic
- If "Type: CLI Application" → Focus on command-line usage, NOT web requests

ONLY analyze systems that ACTUALLY EXIST in this project!
Do NOT hallucinate about infrastructure that isn't there!

`)
	}

	contextBuilder.WriteString(`OUTPUT FORMAT (strict JSON):
{
  "risk_level": "HIGH|MEDIUM|LOW",
  "executive_summary": "One sentence: what changed and why it matters to the business",
  "changes": [
    {
      "file": "exact/file/path.go",
      "function": "FunctionName",
      "line_number": 123,
      "what_changed": "Specific description of the modification",
      "why_it_matters": "Business impact or technical risk"
    }
  ],
  "impacted_systems": [
    {
      "system": "API Gateway|Database|Frontend|etc",
      "impact": "Specific impact description",
      "risk": "Why this is risky or safe"
    }
  ],
  "call_flow_analysis": {
    "entry_points": ["Which user-facing features trigger this code"],
    "dependencies": ["What downstream systems this affects"],
    "breaking_changes": ["Any API contract changes"]
  },
  "recommendations": [
    "Specific action items for the team"
  ]
}

EXAMPLE OUTPUT:
{
  "risk_level": "HIGH",
  "executive_summary": "Authentication middleware modified to use new JWT library, affects all API endpoints",
  "changes": [
    {
      "file": "api/middleware/auth.go",
      "function": "ValidateToken",
      "line_number": 45,
      "what_changed": "Replaced jwt-go library with golang-jwt/jwt/v5",
      "why_it_matters": "Breaking change: token validation algorithm changed from HS256 to RS256"
    }
  ],
  "impacted_systems": [
    {
      "system": "API Gateway",
      "impact": "All authenticated endpoints will reject existing tokens",
      "risk": "Immediate production outage if deployed without coordinated frontend update"
    }
  ],
  "call_flow_analysis": {
    "entry_points": ["POST /api/login", "All /api/* routes with Authorization header"],
    "dependencies": ["Frontend auth service", "Mobile app token storage"],
    "breaking_changes": ["Token format incompatible with v1.2.3 clients"]
  },
  "recommendations": [
    "Deploy backend + frontend simultaneously",
    "Force re-login for all users",
    "Add backward compatibility layer for 24h grace period"
  ]
}

Now analyze the following changes:

`)

	// Add diff
	contextBuilder.WriteString("### GIT DIFF:\n```diff\n")
	if len(diff) > 15000 {
		contextBuilder.WriteString(diff[:15000] + "\n...(diff truncated)...")
	} else {
		contextBuilder.WriteString(diff)
	}
	contextBuilder.WriteString("\n```\n\n")

	// Add call flow context
	contextBuilder.WriteString("### CALL FLOW CONTEXT:\n")
	contextBuilder.WriteString("(Functions that call the changed code, the changed code itself, and what it calls)\n\n")

	totalChars := 0
	maxTotalChars := 40000
	maxFileChars := 5000

	for file, content := range fileContexts {
		if totalChars >= maxTotalChars {
			contextBuilder.WriteString(fmt.Sprintf("\n...(remaining %d files omitted)...\n", len(fileContexts)))
			break
		}

		contextBuilder.WriteString(fmt.Sprintf("\n```\nFile: %s\n", file))

		if len(content) > maxFileChars {
			truncated := content[:maxFileChars]
			contextBuilder.WriteString(truncated + "\n...(truncated)....\n```\n")
			totalChars += maxFileChars
		} else {
			contextBuilder.WriteString(content + "\n```\n")
			totalChars += len(content)
		}
	}

	contextBuilder.WriteString("\n\nREMEMBER: Output ONLY valid JSON matching the schema above. Reference specific files and line numbers.")

	return contextBuilder.String()
}

func makeHTTPCall(req *http.Request) (string, error) {
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	// This helper specifically expects OpenAI format.
	// For generic use, we might duplicate logic or make it smarter,
	// but Anthropic has its own method above.
	var result openAIChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	return result.Choices[0].Message.Content, nil
}
