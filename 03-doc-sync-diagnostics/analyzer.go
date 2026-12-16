package main

import (
	"strings"

	"github.com/tliron/glsp/protocol_3_16"
)

func analyzeKage(uri protocol.DocumentUri, text string) []protocol.Diagnostic {
	var diagnostics []protocol.Diagnostic
	warnSeverity := protocol.DiagnosticSeverityWarning
	source := "kage-lsp"

	if !strings.Contains(text, "//kage:unit pixels") {
		diagnostics = append(diagnostics, protocol.Diagnostic{
			Range: protocol.Range{
				Start: protocol.Position{Line: 0, Character: 0},
				End:   protocol.Position{Line: 0, Character: 12},
			},
			Severity: &warnSeverity,
			Source:   &source,
			Message:  "Missing ''//kage:unit pixels'' directive",
		})
	}
	return diagnostics
}
