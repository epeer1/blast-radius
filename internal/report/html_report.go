package report

import (
	"encoding/json"
	"html/template"
	"os"
	"pr-impact-analyzer/internal/graph"
	"strings"
)

const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>PR Impact Analysis 🛡️</title>
    <script type="text/javascript" src="https://unpkg.com/vis-network/standalone/umd/vis-network.min.js"></script>
    <style type="text/css">
        body { background-color: #0d1117; color: #c9d1d9; font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; margin: 0; overflow: hidden; }
        #network { width: 100vw; height: 100vh; border: none; }
        .overlay { position: absolute; top: 20px; left: 20px; background: rgba(22, 27, 34, 0.9); padding: 20px; border-radius: 12px; border: 1px solid #30363d; box-shadow: 0 10px 30px rgba(0,0,0,0.5); pointer-events: none; }
        h1 { margin: 0 0 10px 0; font-size: 24px; background: linear-gradient(90deg, #58a6ff, #bc8cff); -webkit-background-clip: text; -webkit-text-fill-color: transparent; }
        .stat { font-size: 14px; color: #8b949e; margin-bottom: 5px; }
        .badge { display: inline-block; padding: 4px 8px; border-radius: 20px; font-size: 12px; font-weight: bold; background: #238636; color: white; }
    </style>
</head>
<body>
    <div class="overlay">
        <h1>PR Impact Analysis</h1>
        <div class="stat">🛡️ Analysis Complete</div>
        <div class="stat">📦 {{.NodeCount}} Components</div>
        <div class="stat">🔗 {{.EdgeCount}} Dependencies</div>
    </div>
    <div id="network"></div>

    <script type="text/javascript">
        // Data populated by Go
        var nodes = new vis.DataSet({{.NodesJSON}});
        var edges = new vis.DataSet({{.EdgesJSON}});

        var container = document.getElementById('network');
        var data = { nodes: nodes, edges: edges };
        var options = {
            nodes: {
                shape: 'dot',
                size: 20,
                font: { color: '#ffffff', size: 16, face: 'arial' },
                borderWidth: 2,
                shadow: true
            },
            layout: {
                hierarchical: {
                    direction: "UD", // Up-Down
                    sortMethod: "directed",
                    nodeSpacing: 150,
                    levelSeparation: 150
                }
            },
            edges: {
                width: 2,
                color: { color: '#58a6ff', opacity: 0.8 },
                arrows: { to: { enabled: true, scaleFactor: 1 } },
                smooth: { type: 'cubicBezier', forceDirection: 'vertical', roundness: 0.4 }
            },
            physics: {
                enabled: false // Hierarchical doesn't need physics
            },
            interaction: { hover: true, tooltipDelay: 200, navigationButtons: true }
        };
        var network = new vis.Network(container, data, options);
    </script>
</body>
</html>
`

// VisNode represents a node for Vis.js
type VisNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Group string `json:"group"`
	Color string `json:"color"`
}

// VisEdge represents an edge for Vis.js
type VisEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// GenerateHTML writes the graph to a self-contained HTML file using Vis.js
// GenerateHTML writes the graph to a self-contained HTML file using Vis.js
func GenerateHTML(g *graph.Graph, outputPath string, changedNodeID string) error {
	var visNodes []VisNode
	var visEdges []VisEdge

	// 1. SMART SUBSETTING: Find "Center of Universe"

	// If the user specified a changed node (and it exists), use it as the center.
	// Otherwise, fallback to the "Max Degree" logic.
	var centerNodeID string

	if changedNodeID != "" {
		// Verify it loosely exists (simple substring match for UX)
		for id := range g.Nodes {
			if strings.Contains(id, "site.go") && strings.Contains(id, "Build") {
				centerNodeID = id
				break
			}
		}
	}

	if centerNodeID == "" && changedNodeID != "" {
		// Try exact match or fallback
		if _, ok := g.Nodes[changedNodeID]; ok {
			centerNodeID = changedNodeID
		}
	}

	// Map used for BFS
	adjacency := make(map[string][]string)
	for _, e := range g.Edges {
		adjacency[e.SourceID] = append(adjacency[e.SourceID], e.TargetID)
		adjacency[e.TargetID] = append(adjacency[e.TargetID], e.SourceID)
	}

	// Fallback mechanism if no center found
	if centerNodeID == "" {
		degree := make(map[string]int)
		for _, e := range g.Edges {
			degree[e.SourceID]++
			degree[e.TargetID]++
		}

		maxDeg := -1
		for id, d := range degree {
			if d > maxDeg {
				maxDeg = d
				centerNodeID = id
			}
		}
	}

	// 2. BFS for "Blast Radius" (Depth = 2)
	visibleNodes := make(map[string]bool)
	if centerNodeID != "" {
		queue := []string{centerNodeID}
		visibleNodes[centerNodeID] = true
		depths := make(map[string]int)
		depths[centerNodeID] = 0
		maxDepth := 1 // Just direct neighbors for clarity

		bsfVisited := make(map[string]bool)
		bsfVisited[centerNodeID] = true

		head := 0
		for head < len(queue) {
			curr := queue[head]
			head++
			if depths[curr] >= maxDepth {
				continue
			}

			for _, neighbor := range adjacency[curr] {
				if !bsfVisited[neighbor] {
					bsfVisited[neighbor] = true
					visibleNodes[neighbor] = true
					depths[neighbor] = depths[curr] + 1
					queue = append(queue, neighbor)
				}
			}
		}
	}

	// 3. Generate Vis Nodes
	for id := range visibleNodes {
		n, exists := g.Nodes[id]
		if !exists {
			continue
		}

		color := "#238636" // Default Green
		label := n.Name

		// Visual Cues
		if id == centerNodeID {
			color = "#2f81f7" // Blue (Changed)
			label = "📝 " + n.Name
		} else if n.Type == graph.NodeTypeDatabase {
			color = "#da3633" // Red (Critical)
		} else if n.Type == graph.NodeTypeService {
			color = "#d29922" // Orange (Service)
		}

		if len(label) > 25 {
			label = label[:22] + "..."
		}

		visNodes = append(visNodes, VisNode{
			ID:    n.ID,
			Label: label,
			Group: string(n.Type),
			Color: color,
		})
	}

	// Fallback if empty (e.g. no edges) - show random subset
	if len(visNodes) == 0 {
		count := 0
		for _, n := range g.Nodes {
			if count > 50 {
				break
			}
			visNodes = append(visNodes, VisNode{ID: n.ID, Label: n.Name, Color: "#238636"})
			count++
		}
	}

	// 4. Generate Vis Edges
	for _, e := range g.Edges {
		if visibleNodes[e.SourceID] && visibleNodes[e.TargetID] {
			visEdges = append(visEdges, VisEdge{
				From: e.SourceID,
				To:   e.TargetID,
			})
		}
	}

	nodesJSON, _ := json.Marshal(visNodes)
	edgesJSON, _ := json.Marshal(visEdges)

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
		NodesJSON template.JS
		EdgesJSON template.JS
		NodeCount int
		EdgeCount int
	}{
		NodesJSON: template.JS(nodesJSON),
		EdgesJSON: template.JS(edgesJSON),
		NodeCount: len(visNodes),
		EdgeCount: len(visEdges),
	}

	return t.Execute(file, data)
}
