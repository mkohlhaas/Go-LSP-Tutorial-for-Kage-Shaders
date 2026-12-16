package main

import (
	"github.com/tliron/glsp"
)

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/tliron/glsp/protocol_3_16"
)

type kageSymbol struct {
	Kind       protocol.CompletionItemKind
	Detail     string
	Doc        string
	Deprecated bool
}

var kageBuiltins = map[string]kageSymbol{
	"vec2":  {Kind: protocol.CompletionItemKindStruct, Detail: "vec2(x, y float)", Doc: "2-component float vector"},
	"vec3":  {Kind: protocol.CompletionItemKindStruct, Detail: "vec3(x, y, z float)", Doc: "3-component float vector"},
	"vec4":  {Kind: protocol.CompletionItemKindStruct, Detail: "vec4(x, y, z, w float)", Doc: "4-component float vector"},
	"ivec2": {Kind: protocol.CompletionItemKindStruct, Detail: "ivec2(x, y int)", Doc: "2-component int vector"},
	"ivec3": {Kind: protocol.CompletionItemKindStruct, Detail: "ivec3(x, y, z int)", Doc: "3-component int vector"},
	"ivec4": {Kind: protocol.CompletionItemKindStruct, Detail: "ivec4(x, y, z, w int)", Doc: "4-component int vector"},
	"mat2":  {Kind: protocol.CompletionItemKindStruct, Detail: "mat2(...)", Doc: "2x2 matrix"},
	"mat3":  {Kind: protocol.CompletionItemKindStruct, Detail: "mat3(...)", Doc: "3x3 matrix"},
	"mat4":  {Kind: protocol.CompletionItemKindStruct, Detail: "mat4(...)", Doc: "4x4 matrix"},
	"float": {Kind: protocol.CompletionItemKindKeyword, Detail: "float", Doc: "Floating-point scalar"},
	"int":   {Kind: protocol.CompletionItemKindKeyword, Detail: "int", Doc: "Signed integer"},
	"bool":  {Kind: protocol.CompletionItemKindKeyword, Detail: "bool", Doc: "Boolean"},

	"sin":            {Kind: protocol.CompletionItemKindFunction, Detail: "func sin(x T) T", Doc: "Sine"},
	"cos":            {Kind: protocol.CompletionItemKindFunction, Detail: "func cos(x T) T", Doc: "Cosine"},
	"mix":            {Kind: protocol.CompletionItemKindFunction, Detail: "func mix(x, y, a T) T", Doc: "Linear interpolation"},
	"clamp":          {Kind: protocol.CompletionItemKindFunction, Detail: "func clamp(x, minVal, maxVal T) T", Doc: "Clamp"},
	"smoothstep":     {Kind: protocol.CompletionItemKindFunction, Detail: "func smoothstep(edge0, edge1, x T) T", Doc: "Smooth step"},
	"length":         {Kind: protocol.CompletionItemKindFunction, Detail: "func length(x T) float", Doc: "Vector length"},
	"dot":            {Kind: protocol.CompletionItemKindFunction, Detail: "func dot(x, y T) float", Doc: "Dot product"},
	"normalize":      {Kind: protocol.CompletionItemKindFunction, Detail: "func normalize(x T) T", Doc: "Normalize"},
	"imageSrc0At":    {Kind: protocol.CompletionItemKindFunction, Detail: "func imageSrc0At(pos vec2) vec4", Doc: "Safe sample src 0"},
	"imageDstSize":   {Kind: protocol.CompletionItemKindFunction, Detail: "func imageDstSize() vec2", Doc: "Dest size"},
	"imageDstOrigin": {Kind: protocol.CompletionItemKindFunction, Detail: "func imageDstOrigin() vec2", Doc: "Dest origin"},
}

func init() {
	for i := 1; i <= 3; i++ {
		kageBuiltins[fmt.Sprintf("imageSrc%dOrigin", i)] = kageSymbol{
			Kind:   protocol.CompletionItemKindFunction,
			Detail: fmt.Sprintf("func imageSrc%dOrigin() vec2", i),
			Doc:    fmt.Sprintf("Origin of source image %d", i),
		}
	}
}

var commonSwizzles = []struct {
	Label  string
	Detail string
}{
	{"x", "float"}, {"y", "float"}, {"z", "float"}, {"w", "float"},
	{"xy", "vec2"}, {"xyz", "vec3"}, {"xyzw", "vec4"},
	{"r", "float"}, {"g", "float"}, {"b", "float"}, {"a", "float"},
	{"rg", "vec2"}, {"rgb", "vec3"}, {"rgba", "vec4"},
}

func isDotTrigger(text string, line, char int) bool {
	lines := strings.Split(text, "\n")
	if line >= len(lines) {
		return false
	}
	runes := []rune(lines[line])
	idx := min(char, len(runes)) - 1
	for idx >= 0 && (unicode.IsLetter(runes[idx]) || unicode.IsDigit(runes[idx])) {
		idx--
	}
	return idx >= 0 && runes[idx] == '.'
}

func getSwizzleCompletions() []protocol.CompletionItem {
	var items []protocol.CompletionItem
	kind := protocol.CompletionItemKindField
	format := protocol.InsertTextFormatPlainText
	for _, sw := range commonSwizzles {
		detail := sw.Detail
		items = append(items, protocol.CompletionItem{
			Label:            sw.Label,
			Kind:             &kind,
			Detail:           &detail,
			InsertTextFormat: &format,
		})
	}
	return items
}

type kageSnippet struct {
	Label  string
	Detail string
	Doc    string
	Body   string
}

var kageSnippets = []kageSnippet{
	{
		Label:  "kage-starter",
		Detail: "Complete Kage shader boilerplate",
		Body:   "//kage:unit pixels\n\npackage main\n\nvar ${1:Time} float\n\nfunc Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {\n\t${0:return imageSrc0At(srcPos) * color}\n}",
	},
	{
		Label:  "fragment",
		Detail: "Fragment entrypoint",
		Body:   "func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {\n\t${0:return vec4(1)}\n}",
	},
	{
		Label:  "fori",
		Detail: "Bounded for-loop",
		Body:   "for ${1:i} := 0; ${1:i} < ${2:4}; ${1:i}++ {\n\t$0\n}",
	},
}

func getSnippetCompletions() []protocol.CompletionItem {
	var items []protocol.CompletionItem
	kind := protocol.CompletionItemKindSnippet
	format := protocol.InsertTextFormatSnippet
	for _, snip := range kageSnippets {
		detail := snip.Detail
		insertText := snip.Body
		items = append(items, protocol.CompletionItem{
			Label:            snip.Label,
			Kind:             &kind,
			Detail:           &detail,
			Documentation:    snip.Doc,
			InsertText:       &insertText,
			InsertTextFormat: &format,
		})
	}
	return items
}

func kageCompletion(ctx *glsp.Context, params *protocol.CompletionParams) (any, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	if isDotTrigger(text, int(params.Position.Line), int(params.Position.Character)) {
		return getSwizzleCompletions(), nil
	}

	var items []protocol.CompletionItem

	for name, sym := range kageBuiltins {
		kind := sym.Kind
		detail := sym.Detail
		item := protocol.CompletionItem{
			Label:            name,
			Kind:             &kind,
			Detail:           &detail,
			Documentation:    sym.Doc,
			InsertTextFormat: ptr(protocol.InsertTextFormatPlainText),
		}
		if sym.Deprecated {
			dep := true
			item.Deprecated = &dep
		}
		items = append(items, item)
	}

	items = append(items, getSnippetCompletions()...)

	return items, nil
}

func kageHover(ctx *glsp.Context, params *protocol.HoverParams) (*protocol.Hover, error) {
	docsMu.RLock()
	text := docs[params.TextDocument.URI]
	docsMu.RUnlock()

	word := wordAtPosition(text, int(params.Position.Line), int(params.Position.Character))
	if word == "" {
		return nil, nil
	}

	if sym, ok := kageBuiltins[word]; ok {
		return &protocol.Hover{
			Contents: protocol.MarkupContent{
				Kind:  protocol.MarkupKindMarkdown,
				Value: "```go\n" + sym.Detail + "\n```\n---\n" + sym.Doc,
			},
		}, nil
	}

	return nil, nil
}

func wordAtPosition(text string, line, char int) string {
	lines := strings.Split(text, "\n")
	if line >= len(lines) {
		return ""
	}
	runes := []rune(lines[line])
	if char >= len(runes) {
		return ""
	}
	isIdent := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }
	start, end := char, char
	for start > 0 && isIdent(runes[start-1]) {
		start--
	}
	for end < len(runes) && isIdent(runes[end]) {
		end++
	}
	return string(runes[start:end])
}

func ptr[T any](v T) *T { return &v }
