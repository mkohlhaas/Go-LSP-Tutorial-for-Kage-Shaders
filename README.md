# Kage LSP - Step-by-Step Tutorial

A complete Language Server Protocol (LSP) implementation for Ebitengine's **Kage** shader language, built in Go with `glsp`.

## Complete Step Inventory (24 Steps)

| Step | Directory | Files | New Feature |
|------|-----------|-------|-------------|
| **01** | `01-project-setup` | `go.mod`, `README.md` | Go module initialization |
| **02** | `02-minimal-server` | `main.go`, `go.mod`, `README.md` | Minimal LSP server (initialize/shutdown) |
| **03** | `03-doc-sync-diagnostics` | `analyzer.go`, `main.go`, `go.mod`, `README.md` | Document sync + basic TODO diagnostics |
| **04** | `04-real-compiler-validation` | `analyzer.go`, `main.go`, `go.mod`, `README.md` | **Real Kage compiler via `ebiten.NewShader()`** |
| **05** | `05-hover-completion-snippets` | `+ builtins.go` | Hover, completion, vector swizzles, snippets |
| **06** | `06-goto-definition-doc-symbols` | `+ symbols.go` | Go-to-definition, document symbols (outline) |
| **07** | `07-scope-aware-resolution` | `symbols.go` (updated) | Function-scoped symbols (params, locals) |
| **08** | `08-type-inference` | `+ inference.go`, `formatting.go` | **Recursive AST type inference**, gofmt |
| **09** | `09-code-formatting` | (same as 08) | Formatting already added in 08 |
| **10** | `10-rename-symbol` | `+ rename.go` | Scope-aware AST rename |
| **11** | `11-find-references` | (same as 10) | Find all references |
| **12** | `12-code-actions` | (same as 10) | Quick-fixes (directive, Fragment, v2.10 migration) |
| **13** | `13-signature-help` | (same as 10) | Active parameter hints |
| **14** | `14-semantic-tokens` | (same as 10) | Semantic highlighting |
| **15** | `15-inlay-hints` | (same as 10) | Inline `: type` hints ⚠️ **needs LSP 3.17 / glsp upgrade** |
| **16** | `16-document-highlight` | (same as 10) | Read/write occurrence highlighting |
| **17** | `17-folding-ranges` | (same as 10) | Code folding |
| **18** | `18-unit-testing` | `+ lsp_test.go` | Table-driven tests |
| **19** | `19-packaging-distribution` | `.github/workflows/`, `ftdetect/`, `lsp/` | CI/CD, Neovim plugin structure |
| **20** | `20-neovim-integration` | `+ init.lua` | Complete lazy.nvim config |
| **21** | `21-complete-project` | **All files combined** | Complete project with all 17 source files |
| **22** | `22-readme-docs` | `README.md` | Complete documentation |
| **23** | `23-license` | `LICENSE` (Apache-2.0) | License file |
| **24** | `24-troubleshooting` | `TROUBLESHOOTING.md` | Troubleshooting guide |

---

## Quick Start

### Prerequisites

- Go 1.23+
- **Arch Linux**: `sudo pacman -S base-devel libx11 libxcursor libxrandr libxinerama libxi mesa libxxf86vm`
- **Ubuntu/Debian**: `sudo apt-get install -y libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libgl1-mesa-dev libxxf86vm-dev`

### Build the Complete Project

```bash
cd 21-complete-project
go mod tidy
go build -o kage-lsp .
./kage-lsp --version
# Output: kage-lsp 0.1.0
```

### Run Unit Tests

```bash
cd 18-unit-testing
go mod tidy
go test -v
```

### Neovim Integration

The complete project includes Neovim configuration:

```lua
-- Using lazy.nvim
{
  "youruser/kage-lsp",
  ft = "kage",
  config = function()
    vim.treesitter.language.register("go", "kage")
    vim.lsp.enable("kage_lsp")
  end,
}
```

See `20-neovim-integration/init.lua` for full configuration with inlay hints, folding, and document highlights.

---

## Architecture Highlights

- **Real Compiler Validation**: Uses `ebiten.NewShader()` headlessly for actual Kage compiler diagnostics
- **AST-Based**: Leverages Go's `go/parser` and `go/ast` since Kage uses Go syntax
- **Scope-Aware**: Function-scoped symbols (params, `:=` locals) properly shadow top-level uniforms
- **Type Inference**: Recursive AST evaluation infers `vec2`, `vec3`, `float`, etc. for `:=` variables
- **Safe Renaming**: AST-based rename respects scope and ignores vector swizzles (`.x`, `.y`)
- **Protocol 3.16**: Uses stable `glsp` v0.2.2 — inlay hints (step 15) are **stubbed**; would need `glsp` upgrade to 3.17 (see `15-inlay-hints/README.md`)

---

## File Structure (Step 21)

```
21-complete-project/
├── main.go                 # Entry point, handler registration
├── analyzer.go             # ebiten.NewShader() diagnostics + debouncing
├── builtins.go             # Kage types, math, samplers, swizzles, snippets
├── symbols.go              # AST symbol extraction (top-level + scoped)
├── inference.go            # Recursive AST type inference for :=
├── formatting.go           # gofmt + //kage:unit preservation
├── rename.go               # Scope-aware AST rename
├── lsp_test.go             # Unit tests
├── go.mod                  # Module definition
├── ftdetect/kage.lua       # Neovim filetype detection
├── lsp/kage_lsp.lua        # Native Neovim 0.11+ config
├── .github/workflows/release.yml  # CI/CD
├── init.lua                # Neovim integration example
├── README.md               # Complete documentation
├── LICENSE                 # Apache-2.0
└── TROUBLESHOOTING.md      # Troubleshooting guide
```

---

## License

Apache-2.0 - See `23-license/LICENSE` or `21-complete-project/LICENSE`

---

## Troubleshooting

See `24-troubleshooting/TROUBLESHOOTING.md` for common issues:

- Build-time errors (missing X11 headers on Linux)
- JSON-RPC framing issues (never write to stdout)
- Neovim attachment problems
- Semantic tokens not showing (inlay hints are intentionally stubbed — see step 15)
