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

func kageFoldingRange(ctx *glsp.Context, params *protocol.FoldingRangeParams) ([]protocol.FoldingRange, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	if text == "" {
		return nil, nil
	}

	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", text, parser.ParseComments)
	if file == nil {
		return nil, nil
	}

	var ranges []protocol.FoldingRange
	addRange := func(startPos, endPos token.Pos, kind protocol.FoldingRangeKind) {
		start := fset.Position(startPos)
		end := fset.Position(endPos)
		if start.Line <= 0 || end.Line <= start.Line {
			return
		}
		k := string(kind)
		ranges = append(ranges, protocol.FoldingRange{
			StartLine: uint32(start.Line - 1),
			EndLine:   uint32(end.Line - 1),
			Kind:      &k,
		})
	}

	for _, commentGroup := range file.Comments {
		addRange(commentGroup.Pos(), commentGroup.End(), protocol.FoldingRangeKindComment)
	}

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			return false
		}

		switch node := n.(type) {
		case *ast.BlockStmt:
			addRange(node.Lbrace, node.Rbrace, protocol.FoldingRangeKindRegion)

		case *ast.GenDecl:
			if node.Lparen.IsValid() && node.Rparen.IsValid() {
				addRange(node.Lparen, node.Rparen, protocol.FoldingRangeKindRegion)
			}
		}
		return true
	})

	return ranges, nil
}
