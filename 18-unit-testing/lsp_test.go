package main

import (
	"strings"
	"testing"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

func setTestDoc(t *testing.T, uri protocol.DocumentUri, content string) {
	t.Helper()
	docsMu.Lock()
	docs[uri] = content
	docsMu.Unlock()

	t.Cleanup(func() {
		docsMu.Lock()
		delete(docs, uri)
		docsMu.Unlock()
	})
}

func TestAnalyzeKageDiagnostics(t *testing.T) {
	tests := []struct {
		name            string
		src             string
		wantCount       int
		wantMsgContains string
	}{
		{
			name: "valid shader produces zero diagnostics",
			src: `//kage:unit pixels

package main

var Time float

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	return imageSrc0At(srcPos) * color * abs(sin(Time))
}
`,
			wantCount: 0,
		},
		{
			name: "missing kage:unit directive emits warning",
			src: `package main

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	return vec4(1)
}
`,
			wantCount:       1,
			wantMsgContains: "//kage:unit pixels",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			diags := analyzeKage("file:///test.kage", tc.src)
			if len(diags) != tc.wantCount {
				t.Fatalf("got %d diagnostics, want %d: %+v", len(diags), tc.wantCount, diags)
			}
			if tc.wantMsgContains != "" && len(diags) > 0 {
				if !strings.Contains(diags[0].Message, tc.wantMsgContains) {
					t.Errorf("diagnostic message %q does not contain %q", diags[0].Message, tc.wantMsgContains)
				}
			}
		})
	}
}
