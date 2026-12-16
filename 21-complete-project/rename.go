package main
import (
	"github.com/tliron/glsp"
)

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/tliron/glsp/protocol_3_16"
)

func kagePrepareRename(ctx *glsp.Context, params *protocol.PrepareRenameParams) (any, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	word := wordAtPosition(text, int(params.Position.Line), int(params.Position.Character))
	if word == "" || !isRenameableSymbol(word) {
		return nil, fmt.Errorf("cannot rename built-in or reserved Kage identifier ''%s''", word)
	}

	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", text, 0)
	if file != nil {
		if ident := findIdentAt(fset, file, params.Position.Line, params.Position.Character); ident != nil {
			return nodeToRange(fset, ident), nil
		}
	}

	return nil, nil
}

func kageRename(ctx *glsp.Context, params *protocol.RenameParams) (*protocol.WorkspaceEdit, error) {
	if !token.IsIdentifier(params.NewName) || !isRenameableSymbol(params.NewName) {
		return nil, fmt.Errorf("invalid target identifier ''%s''", params.NewName)
	}

	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	word := wordAtPosition(text, int(params.Position.Line), int(params.Position.Character))
	if word == "" || !isRenameableSymbol(word) {
		return nil, nil
	}

	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", text, 0)
	if file == nil {
		return nil, fmt.Errorf("cannot rename while file has syntax errors")
	}

	enclosingFn := findEnclosingFunc(fset, file, params.Position.Line, params.Position.Character)
	isLocalToFunc := false
	if enclosingFn != nil {
		for _, sym := range extractScopedSymbols(text, params.Position.Line, params.Position.Character) {
			if sym.Name == word && (len(sym.Signature) >= 5 && (sym.Signature[:5] == "param" || sym.Signature[:5] == "local")) {
				isLocalToFunc = true
				break
			}
		}
	}

	var searchRoot ast.Node = file
	if isLocalToFunc && enclosingFn != nil {
		searchRoot = enclosingFn
	}

	var edits []protocol.TextEdit
	ast.Inspect(searchRoot, func(n ast.Node) bool {
		if n == nil { return false }
		if sel, ok := n.(*ast.SelectorExpr); ok {
			ast.Walk(identCollector{target: word, fset: fset, edits: &edits, newName: params.NewName}, sel.X)
			return false
		}
		if ident, ok := n.(*ast.Ident); ok && ident.Name == word {
			edits = append(edits, protocol.TextEdit{
				Range:   nodeToRange(fset, ident),
				NewText: params.NewName,
			})
		}
		return true
	})

	return &protocol.WorkspaceEdit{
		Changes: map[protocol.DocumentUri][]protocol.TextEdit{
			params.TextDocument.URI: edits,
		},
	}, nil
}

type identCollector struct {
	target  string
	newName string
	fset    *token.FileSet
	edits   *[]protocol.TextEdit
}

func (v identCollector) Visit(n ast.Node) ast.Visitor {
	if ident, ok := n.(*ast.Ident); ok && ident.Name == v.target {
		*v.edits = append(*v.edits, protocol.TextEdit{
			Range:   nodeToRange(v.fset, ident),
			NewText: v.newName,
		})
	}
	return v
}

func isRenameableSymbol(name string) bool {
	if name == "Fragment" || name == "Vertex" || name == "main" || name == "_" { return false }
	if _, isBuiltin := kageBuiltins[name]; isBuiltin { return false }
	return !token.Lookup(name).IsKeyword()
}

func nodeToRange(fset *token.FileSet, node ast.Node) protocol.Range {
	start := fset.Position(node.Pos())
	end := fset.Position(node.End())
	return protocol.Range{
		Start: protocol.Position{Line: uint32(max(0, start.Line-1)), Character: uint32(max(0, start.Column-1))},
		End:   protocol.Position{Line: uint32(max(0, end.Line-1)), Character: uint32(max(0, end.Column-1))},
	}
}

func findEnclosingFunc(fset *token.FileSet, file *ast.File, line, char uint32) *ast.FuncDecl {
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			r := nodeToRange(fset, fn)
			if line >= r.Start.Line && line <= r.End.Line { return fn }
		}
	}
	return nil
}

func findIdentAt(fset *token.FileSet, file *ast.File, line, char uint32) *ast.Ident {
	var found *ast.Ident
	ast.Inspect(file, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			r := nodeToRange(fset, ident)
			if r.Start.Line == line && char >= r.Start.Character && char <= r.End.Character {
				found = ident
				return false
			}
		}
		return true
	})
	return found
}
