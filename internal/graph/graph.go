package graph

import (
	"fmt"
	"strings"
)

// NodeType identifies what kind of entity a node represents
type NodeType string

const (
	NodeTypeFunction       NodeType = "FUNCTION"
	NodeTypeService        NodeType = "SERVICE"
	NodeTypeDatabase       NodeType = "DATABASE"
	NodeTypeInfrastructure NodeType = "INFRA" // S3, Queue, etc.
	NodeTypeFile           NodeType = "FILE"
)

// EdgeType describes the relationship between two nodes
type EdgeType string

const (
	EdgeTypeCalls     EdgeType = "CALLS"      // Func A calls Func B
	EdgeTypeImports   EdgeType = "IMPORTS"    // File A imports Lib B
	EdgeTypeReads     EdgeType = "READS"      // Service A reads DB X
	EdgeTypeWrites    EdgeType = "WRITES"     // Service A writes to DB X
	EdgeTypeDependsOn EdgeType = "DEPENDS_ON" // Infra A depends on Infra B
	EdgeTypePartOf    EdgeType = "PART_OF"    // Func A is part of Service B
)

// Node represents a single entity in the dependency graph
type Node struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Type     NodeType          `json:"type"`
	File     string            `json:"file,omitempty"`     // Source file path
	Line     int               `json:"line,omitempty"`     // Line number definition
	Metadata map[string]string `json:"metadata,omitempty"` // Extra info (e.g. HTTP route)
}

// Edge represents a directed connection between two nodes
type Edge struct {
	SourceID string   `json:"source_id"`
	TargetID string   `json:"target_id"`
	Type     EdgeType `json:"type"`
}

// Graph holds the full state of the dependency analysis
type Graph struct {
	Nodes map[string]*Node `json:"nodes"`
	Edges []*Edge          `json:"edges"`
}

// NewGraph creates an empty graph
func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[string]*Node),
		Edges: make([]*Edge, 0),
	}
}

// AddNode adds a node to the graph if it doesn't strictly exist, or updates it
func (g *Graph) AddNode(node *Node) {
	if _, exists := g.Nodes[node.ID]; !exists {
		g.Nodes[node.ID] = node
	}
}

// AddEdge creates a connection between two nodes
func (g *Graph) AddEdge(sourceID, targetID string, relation EdgeType) {
	edge := &Edge{
		SourceID: sourceID,
		TargetID: targetID,
		Type:     relation,
	}
	g.Edges = append(g.Edges, edge)
}

// String returns a simple string representation for debugging
func (g *Graph) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Graph (%d nodes, %d edges)\n", len(g.Nodes), len(g.Edges)))
	for _, e := range g.Edges {
		src := g.Nodes[e.SourceID]
		tgt := g.Nodes[e.TargetID]
		if src != nil && tgt != nil {
			sb.WriteString(fmt.Sprintf("  [%s] %s -> [%s] %s (%s)\n", src.Type, src.Name, tgt.Type, tgt.Name, e.Type))
		}
	}
	return sb.String()
}
