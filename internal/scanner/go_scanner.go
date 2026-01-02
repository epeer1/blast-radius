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
		// Detect Calls (Edges)
		if currentFunc != "" {
			if call, ok := n.(*ast.CallExpr); ok {
				var targetName string

				// Case 1: Simple Local Call -> foo()
				if funIdent, ok := call.Fun.(*ast.Ident); ok {
					targetName = funIdent.Name
				}

				// Case 2: Package/Method Call -> fmt.Println() or obj.Method()
				if funSel, ok := call.Fun.(*ast.SelectorExpr); ok {
					// We need the X part (the package or object)
					if xIdent, ok := funSel.X.(*ast.Ident); ok {
						targetName = xIdent.Name + "." + funSel.Sel.Name
					} else {
						// Complex chain (e.g. foo.bar.Baz()), just take the last part for MVP
						targetName = "Complex." + funSel.Sel.Name
					}
				}

				if targetName != "" {
					// 3. ENHANCED ANALYSIS: Panic Argument Inspection
					// Distinguish 'Guard Clause' (panic("text")) from 'Runtime Crash' (panic(err))
					if targetName == "panic" && len(call.Args) > 0 {
						if _, isString := call.Args[0].(*ast.BasicLit); isString {
							targetName = "panic:invariant" // Defensive coding (Low Risk)
						} else {
							targetName = "panic:runtime" // Real crash risk
						}
					}

					g.AddEdge(currentFunc, "UNKNOWN:"+targetName, graph.EdgeTypeCalls)
				}
			}
		}

		return true
	})

	return nil
}
