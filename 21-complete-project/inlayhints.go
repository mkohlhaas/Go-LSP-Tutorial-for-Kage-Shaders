package main

import (
	"github.com/tliron/glsp"
)

// kageInlayHint is a stub - Inlay Hints require LSP 3.17 / protocol_3_17
// which is not available in glsp v0.2.2 (protocol_3_16)
func kageInlayHint(ctx *glsp.Context, params interface{}) ([]interface{}, error) {
	// Inlay hints require LSP 3.17 (protocol_3_17) which is not available in glsp v0.2.2
	// This is a stub that returns empty hints
	return nil, nil
}
