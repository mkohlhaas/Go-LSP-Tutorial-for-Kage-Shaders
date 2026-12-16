package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"

	"github.com/tliron/glsp"
	"github.com/tliron/glsp/protocol_3_16"
)

type localSymbol struct {
	Name       string
	Kind       protocol.CompletionItemKind
	SymbolKind protocol.SymbolKind
	Signature  string
	Range      protocol.Range
	FullRange  protocol.Range
}

func extractLocalSymbols(text string) []localSymbol {
	var symbols []localSymbol
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", text, 0)
	if file == nil {
		return symbols
	}

	toRange := func(node ast.Node) protocol.Range {
		start := fset.Position(node.Pos())
		end := fset.Position(node.End())
		return protocol.Range{
			Start: protocol.Position{Line: uint32(max(0, start.Line-1)), Character: uint32(max(0, start.Column-1))},
			End:   protocol.Position{Line: uint32(max(0, end.Line-1)), Character: uint32(max(0, end.Column-1))},
		}
	}

	formatNode := func(node ast.Node) string {
		if node == nil {
			return ""
		}
		var buf bytes.Buffer
		_ = printer.Fprint(&buf, fset, node)
		return buf.String()
	}

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.VAR && d.Tok != token.CONST {
				continue
			}
			compKind := protocol.CompletionItemKindVariable
			symKind := protocol.SymbolKindVariable
			prefix := "var "
			if d.Tok == token.CONST {
				compKind = protocol.CompletionItemKindConstant
				symKind = protocol.SymbolKindConstant
				prefix = "const "
			}
			for _, spec := range d.Specs {
				vSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				typeStr := formatNode(vSpec.Type)
				for _, ident := range vSpec.Names {
					sig := prefix + ident.Name
					if typeStr != "" {
						sig += " " + typeStr
					}
					symbols = append(symbols, localSymbol{
						Name: ident.Name, Kind: compKind, SymbolKind: symKind,
						Signature: sig, Range: toRange(ident), FullRange: toRange(vSpec),
					})
				}
			}
		case *ast.FuncDecl:
			sig := formatNode(&ast.FuncDecl{Name: d.Name, Type: d.Type})
			symbols = append(symbols, localSymbol{
				Name: d.Name.Name, Kind: protocol.CompletionItemKindFunction,
				SymbolKind: protocol.SymbolKindFunction, Signature: sig,
				Range: toRange(d.Name), FullRange: toRange(d),
			})
		}
	}
	return symbols
}

func extractScopedSymbols(text string, line, char uint32) []localSymbol {
	symbols := extractLocalSymbols(text)

	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", text, 0)
	if file == nil {
		return symbols
	}

	toRange := func(node ast.Node) protocol.Range {
		start := fset.Position(node.Pos())
		end := fset.Position(node.End())
		return protocol.Range{
			Start: protocol.Position{Line: uint32(max(0, start.Line-1)), Character: uint32(max(0, start.Column-1))},
			End:   protocol.Position{Line: uint32(max(0, end.Line-1)), Character: uint32(max(0, end.Column-1))},
		}
	}

	formatNode := func(node ast.Node) string {
		if node == nil {
			return ""
		}
		var buf bytes.Buffer
		_ = printer.Fprint(&buf, fset, node)
		return buf.String()
	}

	isPosInside := func(r protocol.Range) bool {
		if line < r.Start.Line || line > r.End.Line {
			return false
		}
		if line == r.Start.Line && char < r.Start.Character {
			return false
		}
		if line == r.End.Line && char > r.End.Character {
			return false
		}
		return true
	}

	var localVars []localSymbol

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || !isPosInside(toRange(fn)) {
			continue
		}

		if fn.Type.Params != nil {
			for _, field := range fn.Type.Params.List {
				typeStr := formatNode(field.Type)
				for _, ident := range field.Names {
					localVars = append(localVars, localSymbol{
						Name: ident.Name, Kind: protocol.CompletionItemKindVariable,
						SymbolKind: protocol.SymbolKindVariable,
						Signature:  "param " + ident.Name + " " + typeStr,
						Range:      toRange(ident), FullRange: toRange(field),
					})
				}
			}
		}

		seen := make(map[string]bool)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if n == nil {
				return false
			}
			switch s := n.(type) {
			case *ast.AssignStmt:
				if s.Tok != token.DEFINE {
					return true
				}
				for _, lhs := range s.Lhs {
					ident, ok := lhs.(*ast.Ident)
					if !ok || ident.Name == "_" || seen[ident.Name] {
						continue
					}
					seen[ident.Name] = true
					localVars = append(localVars, localSymbol{
						Name: ident.Name, Kind: protocol.CompletionItemKindVariable,
						SymbolKind: protocol.SymbolKindVariable,
						Signature:  "local " + ident.Name + " (inferred)",
						Range:      toRange(ident), FullRange: toRange(s),
					})
				}
			case *ast.ValueSpec:
				typeStr := formatNode(s.Type)
				for _, ident := range s.Names {
					if ident.Name == "_" || seen[ident.Name] {
						continue
					}
					seen[ident.Name] = true
					sig := "local var " + ident.Name
					if typeStr != "" {
						sig += " " + typeStr
					}
					localVars = append(localVars, localSymbol{
						Name: ident.Name, Kind: protocol.CompletionItemKindVariable,
						SymbolKind: protocol.SymbolKindVariable,
						Signature:  sig, Range: toRange(ident), FullRange: toRange(s),
					})
				}
			}
			return true
		})
		break
	}

	return append(localVars, symbols...)
}

func kageDefinition(ctx *glsp.Context, params *protocol.DefinitionParams) (any, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	word := wordAtPosition(text, int(params.Position.Line), int(params.Position.Character))
	if word == "" {
		return nil, nil
	}

	for _, sym := range extractScopedSymbols(text, params.Position.Line, params.Position.Character) {
		if sym.Name == word {
			return protocol.Location{
				URI:   params.TextDocument.URI,
				Range: sym.Range,
			}, nil
		}
	}
	return nil, nil
}

func kageDocumentSymbol(ctx *glsp.Context, params *protocol.DocumentSymbolParams) (any, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	var docSymbols []protocol.DocumentSymbol
	for _, sym := range extractLocalSymbols(text) {
		detail := sym.Signature
		docSymbols = append(docSymbols, protocol.DocumentSymbol{
			Name:           sym.Name,
			Detail:         &detail,
			Kind:           sym.SymbolKind,
			Range:          sym.FullRange,
			SelectionRange: sym.Range,
		})
	}
	return docSymbols, nil
}
