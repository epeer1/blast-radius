package report

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AIAnalysis represents the structured output from the LLM
type AIAnalysis struct {
	RiskLevel        string `json:"risk_level"`
	ExecutiveSummary string `json:"executive_summary"`
	Changes          []struct {
		File         string `json:"file"`
		Function     string `json:"function"`
		LineNumber   int    `json:"line_number"`
		WhatChanged  string `json:"what_changed"`
		WhyItMatters string `json:"why_it_matters"`
	} `json:"changes"`
	ImpactedSystems []struct {
		System string `json:"system"`
		Impact string `json:"impact"`
		Risk   string `json:"risk"`
	} `json:"impacted_systems"`
	CallFlowAnalysis struct {
		EntryPoints     []string `json:"entry_points"`
		Dependencies    []string `json:"dependencies"`
		BreakingChanges []string `json:"breaking_changes"`
	} `json:"call_flow_analysis"`
	Recommendations []string `json:"recommendations"`
}

// FormatAIResponse parses and formats the AI response into a readable report
func FormatAIResponse(rawResponse string) string {
	var report strings.Builder

	// Try to parse as JSON
	var analysis AIAnalysis
	err := json.Unmarshal([]byte(rawResponse), &analysis)

	if err != nil {
		// Try extracting from markdown code blocks
		if strings.Contains(rawResponse, "```json") {
			start := strings.Index(rawResponse, "```json")
			if start != -1 {
				start += 7
				end := strings.Index(rawResponse[start:], "```")
				if end != -1 {
					jsonStr := rawResponse[start : start+end]
					err = json.Unmarshal([]byte(jsonStr), &analysis)
				}
			}
		}

		// If still can't parse, return raw
		if err != nil {
			report.WriteString("📋 AI Analysis:\n\n")
			report.WriteString(rawResponse)
			return report.String()
		}
	}

	// Format as structured report
	report.WriteString(fmt.Sprintf("🎯 RISK LEVEL: %s\n\n", getRiskEmoji(analysis.RiskLevel)))
	report.WriteString(fmt.Sprintf("📝 EXECUTIVE SUMMARY:\n%s\n\n", wrapText(analysis.ExecutiveSummary, 80)))

	// Changes section
	if len(analysis.Changes) > 0 {
		report.WriteString("🔧 CODE CHANGES:\n")
		for i, change := range analysis.Changes {
			report.WriteString(fmt.Sprintf("\n%d. %s:%d in %s()\n", i+1, change.File, change.LineNumber, change.Function))
			report.WriteString(fmt.Sprintf("   What: %s\n", change.WhatChanged))
			report.WriteString(fmt.Sprintf("   Why:  %s\n", change.WhyItMatters))
		}
		report.WriteString("\n")
	}

	// Impacted systems
	if len(analysis.ImpactedSystems) > 0 {
		report.WriteString("⚠️  IMPACTED SYSTEMS:\n")
		for _, system := range analysis.ImpactedSystems {
			report.WriteString(fmt.Sprintf("\n   • %s\n", system.System))
			report.WriteString(fmt.Sprintf("     Impact: %s\n", system.Impact))
			report.WriteString(fmt.Sprintf("     Risk:   %s\n", system.Risk))
		}
		report.WriteString("\n")
	}

	// Call flow
	if len(analysis.CallFlowAnalysis.EntryPoints) > 0 || len(analysis.CallFlowAnalysis.Dependencies) > 0 {
		report.WriteString("🔗 CALL FLOW ANALYSIS:\n")
		if len(analysis.CallFlowAnalysis.EntryPoints) > 0 {
			report.WriteString("   Entry Points:\n")
			for _, ep := range analysis.CallFlowAnalysis.EntryPoints {
				report.WriteString(fmt.Sprintf("   • %s\n", ep))
			}
		}
		if len(analysis.CallFlowAnalysis.Dependencies) > 0 {
			report.WriteString("   Dependencies:\n")
			for _, dep := range analysis.CallFlowAnalysis.Dependencies {
				report.WriteString(fmt.Sprintf("   • %s\n", dep))
			}
		}
		if len(analysis.CallFlowAnalysis.BreakingChanges) > 0 {
			report.WriteString("   ⚠️  Breaking Changes:\n")
			for _, bc := range analysis.CallFlowAnalysis.BreakingChanges {
				report.WriteString(fmt.Sprintf("   • %s\n", bc))
			}
		}
		report.WriteString("\n")
	}

	// Recommendations
	if len(analysis.Recommendations) > 0 {
		report.WriteString("💡 RECOMMENDATIONS:\n")
		for i, rec := range analysis.Recommendations {
			report.WriteString(fmt.Sprintf("   %d. %s\n", i+1, rec))
		}
	}

	return report.String()
}

func getRiskEmoji(level string) string {
	switch strings.ToUpper(level) {
	case "HIGH", "CRITICAL":
		return "🔴 HIGH"
	case "MEDIUM":
		return "🟡 MEDIUM"
	case "LOW":
		return "🟢 LOW"
	default:
		return "⚪ " + level
	}
}

func wrapText(text string, width int) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return text
	}

	var lines []string
	var currentLine string

	for _, word := range words {
		if len(currentLine)+len(word)+1 > width {
			if currentLine != "" {
				lines = append(lines, currentLine)
			}
			currentLine = word
		} else {
			if currentLine == "" {
				currentLine = word
			} else {
				currentLine += " " + word
			}
		}
	}
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return strings.Join(lines, "\n")
}
