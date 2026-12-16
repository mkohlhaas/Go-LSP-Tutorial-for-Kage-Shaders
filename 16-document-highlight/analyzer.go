package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tliron/glsp/protocol_3_16"
)

var kageErrRegex = regexp.MustCompile(`^(\d+):(\d+):\s*(.+)$`)

func analyzeKage(uri protocol.DocumentUri, text string) []protocol.Diagnostic {
	var diagnostics []protocol.Diagnostic
	errSeverity := protocol.DiagnosticSeverityError
	warnSeverity := protocol.DiagnosticSeverityWarning
	source := "kage-compiler"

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

	compileErr := compileKageSafe([]byte(text))
	if compileErr == nil {
		return diagnostics
	}

	for _, rawLine := range strings.Split(compileErr.Error(), "\n") {
		lineStr := strings.TrimSpace(rawLine)
		if lineStr == "" {
			continue
		}
		lineStr = strings.TrimPrefix(lineStr, string(uri)+":")

		if matches := kageErrRegex.FindStringSubmatch(lineStr); len(matches) == 4 {
			lineNum, _ := strconv.Atoi(matches[1])
			colNum, _ := strconv.Atoi(matches[2])
			msg := matches[3]

			lspLine := uint32(max(0, lineNum-1))
			lspCol := uint32(max(0, colNum-1))

			diagnostics = append(diagnostics, protocol.Diagnostic{
				Range: protocol.Range{
					Start: protocol.Position{Line: lspLine, Character: lspCol},
					End:   protocol.Position{Line: lspLine, Character: lspCol + 1},
				},
				Severity: &errSeverity,
				Source:   &source,
				Message:  msg,
			})
		} else {
			diagnostics = append(diagnostics, protocol.Diagnostic{
				Range: protocol.Range{
					Start: protocol.Position{Line: 0, Character: 0},
					End:   protocol.Position{Line: 0, Character: 1},
				},
				Severity: &errSeverity,
				Source:   &source,
				Message:  lineStr,
			})
		}
	}
	return diagnostics
}

func compileKageSafe(src []byte) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("1:1: shader compiler panic: %v", r)
		}
	}()
	_, err = ebiten.NewShader(src)
	return err
}
