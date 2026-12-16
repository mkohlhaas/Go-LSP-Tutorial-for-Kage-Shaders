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

func kageReferences(ctx *glsp.Context, params *protocol.ReferenceParams) ([]protocol.Location, error) {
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
	var declRange *protocol.Range

	for _, sym := range extractScopedSymbols(text, params.Position.Line, params.Position.Character) {
		if sym.Name == word {
			r := sym.Range
			declRange = &r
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

	var locations []protocol.Location
	addIdent := func(ident *ast.Ident) {
		if ident.Name != word {
			return
		}
		r := nodeToRange(fset, ident)
		if !params.Context.IncludeDeclaration && declRange != nil && r == *declRange {
			return
		}
		locations = append(locations, protocol.Location{
			URI:   params.TextDocument.URI,
			Range: r,
		})
	}

	ast.Inspect(searchRoot, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if sel, ok := n.(*ast.SelectorExpr); ok {
			ast.Inspect(sel.X, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok {
					addIdent(id)
				}
				return true
			})
			return false
		}
		if ident, ok := n.(*ast.Ident); ok {
			addIdent(ident)
		}
		return true
	})

	return locations, nil
}
