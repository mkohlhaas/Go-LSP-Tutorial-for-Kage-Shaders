package main
import (
	"github.com/tliron/glsp"
)

import (
	"go/format"
	"strings"

	"github.com/tliron/glsp/protocol_3_16"
)

func kageFormatting(ctx *glsp.Context, params *protocol.DocumentFormattingParams) ([]protocol.TextEdit, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	formattedBytes, err := format.Source([]byte(text))
	if err != nil {
		return nil, nil
	}

	formatted := preserveKageDirectiveSpacing(string(formattedBytes))
	if formatted == text {
		return nil, nil
	}

	lines := strings.Split(text, "\n")
	lastLine := uint32(len(lines) - 1)
	lastCol := uint32(len([]rune(lines[lastLine])))

	return []protocol.TextEdit{{
		Range: protocol.Range{
			Start: protocol.Position{Line: 0, Character: 0},
			End:   protocol.Position{Line: lastLine, Character: lastCol},
		},
		NewText: formatted,
	}}, nil
}

func preserveKageDirectiveSpacing(src string) string {
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines)-1; i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "//kage:") &&
			strings.HasPrefix(strings.TrimSpace(lines[i+1]), "package ") {
			lines[i] = strings.TrimSpace(lines[i]) + "\n"
			break
		}
	}
	return strings.Join(lines, "\n")
}
