package main
import (
	"github.com/tliron/glsp"
)

import (
	"strings"
	"unicode"

	"github.com/tliron/glsp/protocol_3_16"
)

func kageSignatureHelp(ctx *glsp.Context, params *protocol.SignatureHelpParams) (*protocol.SignatureHelp, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	funcName, activeParam := findCallContext(text, int(params.Position.Line), int(params.Position.Character))
	if funcName == "" {
		return nil, nil
	}

	var sigLabel, doc string

	if sym, ok := kageBuiltins[funcName]; ok && sym.Kind == protocol.CompletionItemKindFunction {
		sigLabel = sym.Detail
		doc = sym.Doc
	} else {
		for _, sym := range extractLocalSymbols(text) {
			if sym.Name == funcName && sym.Kind == protocol.CompletionItemKindFunction {
				sigLabel = sym.Signature
				break
			}
		}
	}

	if sigLabel == "" {
		return nil, nil
	}

	paramInfos := parseSignatureParameters(sigLabel)
	activeIdx := uint32(activeParam)
	if len(paramInfos) > 0 && int(activeIdx) >= len(paramInfos) {
		activeIdx = uint32(len(paramInfos) - 1)
	}

	activeSig := uint32(0)
	sigInfo := protocol.SignatureInformation{
		Label:      sigLabel,
		Parameters: paramInfos,
	}
	if doc != "" {
		sigInfo.Documentation = protocol.MarkupContent{
			Kind:  protocol.MarkupKindMarkdown,
			Value: doc,
		}
	}

	return &protocol.SignatureHelp{
		Signatures:      []protocol.SignatureInformation{sigInfo},
		ActiveSignature: &activeSig,
		ActiveParameter: &activeIdx,
	}, nil
}

func findCallContext(text string, line, char int) (string, int) {
	lines := strings.Split(text, "\n")
	if line >= len(lines) {
		return "", 0
	}

	var sb strings.Builder
	for i := 0; i < line; i++ {
		sb.WriteString(lines[i])
		sb.WriteByte('\n')
	}
	runes := []rune(lines[line])
	sb.WriteString(string(runes[:min(char, len(runes))]))
	prefix := []rune(sb.String())

	depth := 0
	commas := 0
	openParenIdx := -1

	for i := len(prefix) - 1; i >= 0; i-- {
		switch prefix[i] {
		case ')':
			depth++
		case '(':
			if depth == 0 {
				openParenIdx = i
			} else {
				depth--
			}
		case ',':
			if depth == 0 {
				commas++
			}
		}
		if openParenIdx != -1 {
			break
		}
	}

	if openParenIdx <= 0 {
		return "", 0
	}

	end := openParenIdx
	for end > 0 && unicode.IsSpace(prefix[end-1]) {
		end--
	}
	start := end
	for start > 0 && (unicode.IsLetter(prefix[start-1]) || unicode.IsDigit(prefix[start-1]) || prefix[start-1] == '_') {
		start--
	}

	return string(prefix[start:end]), commas
}

func parseSignatureParameters(sig string) []protocol.ParameterInformation {
	openIdx := strings.IndexByte(sig, '(')
	closeIdx := strings.IndexByte(sig, ')')
	if openIdx == -1 || closeIdx <= openIdx+1 {
		return nil
	}

	paramList := sig[openIdx+1 : closeIdx]
	var params []protocol.ParameterInformation
	for _, raw := range strings.Split(paramList, ",") {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			params = append(params, protocol.ParameterInformation{
				Label: trimmed,
			})
		}
	}
	return params
}
