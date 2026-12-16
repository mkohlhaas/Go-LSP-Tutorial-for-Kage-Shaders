package main
import (
	"github.com/tliron/glsp"
)

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/tliron/glsp/protocol_3_16"
)

func kageDocumentHighlight(ctx *glsp.Context, params *protocol.DocumentHighlightParams) ([]protocol.DocumentHighlight, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	word := wordAtPosition(text, int(params.Position.Line), int(params.Position.Character))
	if word == "" || word == "_" || token.Lookup(word).IsKeyword() {
		return nil, nil
	}

	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", text, 0)
	if file == nil {
		return nil, nil
	}

	enclosingFn := findEnclosingFunc(fset, file, params.Position.Line, params.Position.Character)
	isLocalToFunc := false

	for _, sym := range extractScopedSymbols(text, params.Position.Line, params.Position.Character) {
		if sym.Name == word {
			if len(sym.Signature) >= 5 && (sym.Signature[:5] == "param" || sym.Signature[:5] == "local") {
				isLocalToFunc = true
			}
			break
		}
	}

	var searchRoot ast.Node = file
	if isLocalToFunc && enclosingFn != nil {
		searchRoot = enclosingFn
	}

	writePositions := make(map[token.Pos]bool)
	ast.Inspect(searchRoot, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == word {
					writePositions[id.Pos()] = true
				}
			}
		case *ast.ValueSpec:
			for _, id := range node.Names {
				if id.Name == word {
					writePositions[id.Pos()] = true
				}
			}
		case *ast.FuncDecl:
			if node.Name.Name == word {
				writePositions[node.Name.Pos()] = true
			}
			if node.Type.Params != nil {
				for _, field := range node.Type.Params.List {
					for _, id := range field.Names {
						if id.Name == word {
							writePositions[id.Pos()] = true
						}
					}
				}
			}
		case *ast.IncDecStmt:
			if id, ok := node.X.(*ast.Ident); ok && id.Name == word {
				writePositions[id.Pos()] = true
			}
		}
		return true
	})

	var highlights []protocol.DocumentHighlight
	addHighlight := func(ident *ast.Ident) {
		if ident.Name != word {
			return
		}
		kind := protocol.DocumentHighlightKindRead
		if writePositions[ident.Pos()] {
			kind = protocol.DocumentHighlightKindWrite
		}
		highlights = append(highlights, protocol.DocumentHighlight{
			Range: nodeToRange(fset, ident),
			Kind:  &kind,
		})
	}

	ast.Inspect(searchRoot, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if sel, ok := n.(*ast.SelectorExpr); ok {
			ast.Inspect(sel.X, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok {
					addHighlight(id)
				}
				return true
			})
			return false
		}
		if ident, ok := n.(*ast.Ident); ok {
			addHighlight(ident)
		}
		return true
	})

	return highlights, nil
}
