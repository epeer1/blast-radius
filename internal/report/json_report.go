package report

import (
	"encoding/json"
	"os"
	"pr-impact-analyzer/internal/graph"
)

// GenerateJSON writes the graph to a JSON file
func GenerateJSON(g *graph.Graph, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(g)
}
