package scanner

import "pr-impact-analyzer/internal/graph"

// Scanner is the interface that every language parser must implement
type Scanner interface {
	// Scan parses a file and adds findings to the graph
	Scan(filepath string, content []byte, g *graph.Graph) error

	// Supports returns true if this scanner handles the given file extension
	Supports(ext string) bool
}
