# 21-complete-project

**Full project with all 17 source files**

```bash
go mod tidy
go build -o kage-lsp .
./kage-lsp --version
```

Files:
- `main.go` - Entry point, handler registration
- `analyzer.go` - ebiten.NewShader() diagnostics
- `builtins.go` - Kage types, math, samplers, swizzles, snippets
- `symbols.go` - AST symbol extraction
- `inference.go` - Recursive AST type inference
- `formatting.go` - gofmt + //kage:unit preservation
- `rename.go` - Scope-aware AST rename
- `references.go` - Find all references
- `codeactions.go` - Quick-fixes
- `signature.go` - Signature help
- `semantictokens.go` - Semantic highlighting
- `inlayhints.go` - Inline type hints
- `highlight.go` - Document highlighting
- `folding.go` - Code folding
- `lsp_test.go` - Unit tests
- `go.mod / go.sum`
- `ftdetect/kage.lua` - Neovim filetype
- `lsp/kage_lsp.lua` - Native Neovim 0.11+ config
- `.github/workflows/release.yml` - CI/CD
- `README.md`, `LICENSE`, `TROUBLESHOOTING.md`