package main
import (
	"github.com/tliron/glsp"
)

import (
	"strings"

	"github.com/tliron/glsp/protocol_3_16"
)

func kageCodeAction(ctx *glsp.Context, params *protocol.CodeActionParams) (any, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	if text == "" {
		return nil, nil
	}

	var actions []protocol.CodeAction
	quickFix := protocol.CodeActionKindQuickFix
	isPreferred := true

	if !strings.Contains(text, "//kage:unit") {
		var matchingDiags []protocol.Diagnostic
		for _, d := range params.Context.Diagnostics {
			if strings.Contains(d.Message, "//kage:unit") {
				matchingDiags = append(matchingDiags, d)
			}
		}

		actions = append(actions, protocol.CodeAction{
			Title:       "Insert '//kage:unit pixels' directive",
			Kind:        &quickFix,
			Diagnostics: matchingDiags,
			IsPreferred: &isPreferred,
			Edit: &protocol.WorkspaceEdit{
				Changes: map[protocol.DocumentUri][]protocol.TextEdit{
					params.TextDocument.URI: {{
						Range: protocol.Range{
							Start: protocol.Position{Line: 0, Character: 0},
							End:   protocol.Position{Line: 0, Character: 0},
						},
						NewText: "//kage:unit pixels\n\n",
					}},
				},
			},
		})
	}

	if !strings.Contains(text, "func Fragment(") {
		var matchingDiags []protocol.Diagnostic
		for _, d := range params.Context.Diagnostics {
			if strings.Contains(d.Message, "Fragment") {
				matchingDiags = append(matchingDiags, d)
			}
		}

		lines := strings.Split(text, "\n")
		lastLineIdx := uint32(len(lines) - 1)
		lastLineLen := uint32(len([]rune(lines[lastLineIdx])))

		prefix := "\n\n"
		if strings.TrimSpace(text) == "" {
			prefix = ""
		}

		actions = append(actions, protocol.CodeAction{
			Title:       "Generate 'Fragment' entrypoint skeleton",
			Kind:        &quickFix,
			Diagnostics: matchingDiags,
			IsPreferred: &isPreferred,
			Edit: &protocol.WorkspaceEdit{
				Changes: map[protocol.DocumentUri][]protocol.TextEdit{
					params.TextDocument.URI: {{
						Range: protocol.Range{
							Start: protocol.Position{Line: lastLineIdx, Character: lastLineLen},
							End:   protocol.Position{Line: lastLineIdx, Character: lastLineLen},
						},
						NewText: prefix + "func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {\n\treturn imageSrc0At(srcPos) * color\n}\n",
					}},
				},
			},
		})
	}

	lines := strings.Split(text, "\n")
	lineIdx := int(params.Range.Start.Line)
	if lineIdx < len(lines) {
		lineText := lines[lineIdx]
		replacements := []struct{ oldName, newName string }{
			{"imageSrc1At(", "imageSrc1AtFromSrc0Pos("},
			{"imageSrc2At(", "imageSrc2AtFromSrc0Pos("},
			{"imageSrc3At(", "imageSrc3AtFromSrc0Pos("},
			{"imageSrc1UnsafeAt(", "imageSrc1UnsafeAtFromSrc0Pos("},
			{"imageSrc2UnsafeAt(", "imageSrc2UnsafeAtFromSrc0Pos("},
			{"imageSrc3UnsafeAt(", "imageSrc3UnsafeAtFromSrc0Pos("},
		}

		for _, rep := range replacements {
			if col := strings.Index(lineText, rep.oldName); col != -1 {
				actions = append(actions, protocol.CodeAction{
					Title: "Replace with '" + strings.TrimSuffix(rep.newName, "(") + "'",
					Kind:  &quickFix,
					Edit: &protocol.WorkspaceEdit{
						Changes: map[protocol.DocumentUri][]protocol.TextEdit{
							params.TextDocument.URI: {{
								Range: protocol.Range{
									Start: protocol.Position{Line: uint32(lineIdx), Character: uint32(col)},
									End:   protocol.Position{Line: uint32(lineIdx), Character: uint32(col + len(rep.oldName))},
								},
								NewText: rep.newName,
							}},
						},
					},
				})
			}
		}
	}

	return actions, nil
}
