package report

import (
	"fmt"
	"html/template"
	"os"
	"pr-impact-analyzer/internal/graph"
	"strings"
)

const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>PR Impact Analysis</title>
    <script type="module">
      import mermaid from 'https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.esm.min.mjs';
      mermaid.initialize({ startOnLoad: true });
    </script>
    <style>
        body { font-family: sans-serif; padding: 20px; }
        .node { stroke: #333; fill: #fff; }
        .critical { fill: #ffcccc; stroke: #ff0000; }
    </style>
</head>
<body>
    <h1>PR Impact Analysis 🛡️</h1>
    <p>Visualizing dependencies and reachability.</p>
    
    <div class="mermaid">
        graph TD
        {{.GraphDefinition}}
    </div>
</body>
</html>
`

// GenerateHTML writes the graph to a self-contained HTML file using Mermaid.js
func GenerateHTML(g *graph.Graph, outputPath string) error {
	// 1. Convert Graph to Mermaid Syntax
	var sb strings.Builder

	// Limit nodes to prevent browser crash on huge graphs (like Hugo)
	// For MVP, we'll just take the first 50 edges to demonstrate
	count := 0
	maxEdges := 50

	for _, e := range g.Edges {
		if count >= maxEdges {
			break
		}
		// Sanitize IDs for mermaid (remove spaces, colons, etc)
		srcID := sanitize(e.SourceID)
		tgtID := sanitize(e.TargetID)

		// A[Name] --> B[Name]
		sb.WriteString(fmt.Sprintf("    %s[\"%s\"] --> %s[\"%s\"]\n", srcID, e.SourceID, tgtID, e.TargetID))
		count++
	}

	// 2. Render Template
	t, err := template.New("report").Parse(htmlTemplate)
	if err != nil {
		return err
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	data := struct {
		GraphDefinition string
	}{
		GraphDefinition: sb.String(),
	}

	return t.Execute(file, data)
}

func sanitize(id string) string {
	// Simple hash or cleanup
	replacer := strings.NewReplacer(":", "_", "\\", "_", ".", "_", "-", "_", " ", "_")
	return replacer.Replace(id)
}
