package main
import (
	"github.com/tliron/glsp"
)

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"

	"github.com/tliron/glsp/protocol_3_16"
)

const (
	semTokType      = iota // 0: vec2, vec4, mat4, float
	semTokFunction         // 1: imageSrc0At, mix, helper funcs
	semTokVariable         // 2: uniforms & local vars
	semTokParameter        // 3: Fragment/helper parameters
	semTokProperty         // 4: vector swizzles (.xy, .rgba)
)

const (
	semModDeclaration = 1 << iota // 1
	semModReadonly                // 2 (uniforms & consts)
	semModDefaultLib              // 4 (Kage built-ins)
)

var (
	semanticTokenTypes     = []string{"type", "function", "variable", "parameter", "property"}
	semanticTokenModifiers = []string{"declaration", "readonly", "defaultLibrary"}
)

type rawToken struct {
	line      uint32
	startChar uint32
	length    uint32
	tokType   uint32
	modifiers uint32
}

func kageSemanticTokensFull(ctx *glsp.Context, params *protocol.SemanticTokensParams) (*protocol.SemanticTokens, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", text, parser.ParseComments)
	if file == nil {
		return &protocol.SemanticTokens{Data: []uint32{}}, nil
	}

	uniforms := make(map[string]bool)
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && (gen.Tok == token.VAR || gen.Tok == token.CONST) {
			for _, spec := range gen.Specs {
				if vSpec, ok := spec.(*ast.ValueSpec); ok {
					for _, ident := range vSpec.Names {
						uniforms[ident.Name] = true
					}
				}
			}
		}
	}

	var tokens []rawToken
	addToken := func(ident *ast.Ident, tokType, mods uint32) {
		if ident == nil || ident.Name == "_" {
			return
		}
		pos := fset.Position(ident.Pos())
		if pos.Line <= 0 || pos.Column <= 0 {
			return
		}
		tokens = append(tokens, rawToken{
			line:      uint32(pos.Line - 1),
			startChar: uint32(pos.Column - 1),
			length:    uint32(len([]rune(ident.Name))),
			tokType:   tokType,
			modifiers: mods,
		})
	}

	activeParams := make(map[string]bool)

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			return false
		}

		switch node := n.(type) {
		case *ast.FuncDecl:
			activeParams = make(map[string]bool)
			addToken(node.Name, semTokFunction, semModDeclaration)
			if node.Type.Params != nil {
				for _, field := range node.Type.Params.List {
					if typeIdent, ok := field.Type.(*ast.Ident); ok {
						addToken(typeIdent, semTokType, semModDefaultLib)
					}
					for _, pIdent := range field.Names {
						activeParams[pIdent.Name] = true
						addToken(pIdent, semTokParameter, semModDeclaration)
					}
				}
			}
			if node.Type.Results != nil {
				for _, field := range node.Type.Results.List {
					if typeIdent, ok := field.Type.(*ast.Ident); ok {
						addToken(typeIdent, semTokType, semModDefaultLib)
					}
				}
			}
			if node.Body != nil {
				ast.Inspect(node.Body, func(bodyNode ast.Node) bool {
					return visitExprOrStmt(bodyNode, uniforms, activeParams, addToken)
				})
			}
			return false

		case *ast.ValueSpec:
			if typeIdent, ok := node.Type.(*ast.Ident); ok {
				addToken(typeIdent, semTokType, semModDefaultLib)
			}
			for _, ident := range node.Names {
				addToken(ident, semTokVariable, semModDeclaration|semModReadonly)
			}
			for _, val := range node.Values {
				ast.Inspect(val, func(vNode ast.Node) bool {
					return visitExprOrStmt(vNode, uniforms, activeParams, addToken)
				})
			}
			return false
		}

		return true
	})

	sort.Slice(tokens, func(i, j int) bool {
		if tokens[i].line != tokens[j].line {
			return tokens[i].line < tokens[j].line
		}
		return tokens[i].startChar < tokens[j].startChar
	})

	data := make([]uint32, 0, len(tokens)*5)
	var prevLine, prevChar uint32
	for _, tok := range tokens {
		deltaLine := tok.line - prevLine
		deltaStart := tok.startChar
		if deltaLine == 0 {
			deltaStart = tok.startChar - prevChar
		}
		data = append(data, deltaLine, deltaStart, tok.length, tok.tokType, tok.modifiers)
		prevLine = tok.line
		prevChar = tok.startChar
	}

	return &protocol.SemanticTokens{Data: data}, nil
}

func visitExprOrStmt(
	n ast.Node,
	uniforms, activeParams map[string]bool,
	addToken func(*ast.Ident, uint32, uint32),
) bool {
	if n == nil {
		return false
	}

	switch node := n.(type) {
	case *ast.SelectorExpr:
		addToken(node.Sel, semTokProperty, 0)
		visitExprOrStmt(node.X, uniforms, activeParams, addToken)
		return false

	case *ast.CallExpr:
		if fnIdent, ok := node.Fun.(*ast.Ident); ok {
			if sym, isBuiltin := kageBuiltins[fnIdent.Name]; isBuiltin {
				if sym.Kind == protocol.CompletionItemKindStruct || sym.Kind == protocol.CompletionItemKindKeyword {
					addToken(fnIdent, semTokType, semModDefaultLib)
				} else {
					addToken(fnIdent, semTokFunction, semModDefaultLib)
				}
			} else {
				addToken(fnIdent, semTokFunction, 0)
			}
		}
		for _, arg := range node.Args {
			ast.Inspect(arg, func(a ast.Node) bool {
				return visitExprOrStmt(a, uniforms, activeParams, addToken)
			})
		}
		return false

	case *ast.Ident:
		if sym, isBuiltin := kageBuiltins[node.Name]; isBuiltin {
			if sym.Kind == protocol.CompletionItemKindStruct || sym.Kind == protocol.CompletionItemKindKeyword {
				addToken(node, semTokType, semModDefaultLib)
			} else {
				addToken(node, semTokFunction, semModDefaultLib)
			}
		} else if activeParams[node.Name] {
			addToken(node, semTokParameter, 0)
		} else if uniforms[node.Name] {
			addToken(node, semTokVariable, semModReadonly)
		}
		return false
	}

	return true
}
