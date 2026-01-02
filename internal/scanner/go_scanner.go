package scanner

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"pr-impact-analyzer/internal/graph"
)

type GoScanner struct{}

func NewGoScanner() *GoScanner {
	return &GoScanner{}
}

func (s *GoScanner) Supports(ext string) bool {
	return ext == ".go"
}

func (s *GoScanner) Scan(path string, content []byte, g *graph.Graph) error {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, path, content, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse go file %s: %w", path, err)
	}

	// 1. Identify Functions (Nodes)
	currentFunc := ""
	ast.Inspect(node, func(n ast.Node) bool {
		// Detect Function Declarations
		if fn, ok := n.(*ast.FuncDecl); ok {
			fnName := fn.Name.Name

			// Handle receiver (methods)
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				typeExpr := fn.Recv.List[0].Type
				// distinct between pointer and value receiver
				if star, ok := typeExpr.(*ast.StarExpr); ok {
					if ident, ok := star.X.(*ast.Ident); ok {
						fnName = ident.Name + "." + fnName
					}
				} else if ident, ok := typeExpr.(*ast.Ident); ok {
					fnName = ident.Name + "." + fnName
				}
			}

			// Add Node to Graph
			funcNode := &graph.Node{
				ID:   path + ":" + fnName,
				Name: fnName,
				Type: graph.NodeTypeFunction,
				File: path,
				Line: fset.Position(fn.Pos()).Line,
			}
			g.AddNode(funcNode)
			currentFunc = funcNode.ID // Set context for identifying calls inside this func
		}

		// Detect Calls (Edges)
		// Only if we are inside a function
		if currentFunc != "" {
			if call, ok := n.(*ast.CallExpr); ok {
				if funIdent, ok := call.Fun.(*ast.Ident); ok {
					// Simple call: "foo()"
					targetName := funIdent.Name
					// Approximate ID (In a real semantic analyzer, we'd resolve imports)
					// For MVP, we assume it's in the same package/file or globally unique
					// targetID := filepath.Dir(path) + string(filepath.Separator) + targetName

					// Often we don't know the file yet, so we'll make an "Imprecise" node or just link by name
					// For this MVP, let's link to a hypothetical ID.
					// A better approach for MVP:
					// Just record the name dependency

					// Let's create a placeholder node for the target if it doesn't exist
					// Note: This is weak sauce. Better to do a 2-pass scan.
					// But for now, we just record the edge.

					g.AddEdge(currentFunc, "UNKNOWN:"+targetName, graph.EdgeTypeCalls)
				}
			}
		}

		return true
	})

	return nil
}
