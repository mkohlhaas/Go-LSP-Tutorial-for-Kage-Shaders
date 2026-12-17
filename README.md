# Kage LSP Tutorial (Go + glsp)

A step-by-step tutorial repository for building a **Language Server Protocol (LSP)** server for [Ebitengine's Kage](https://ebitengine.org/en/documents/shader.html) shader language in Go, using [`glsp`](https://github.com/tliron/glsp).

This repo is both:
- a learning path (24 incremental steps), and
- a reference implementation (the complete, working server in `21-complete-project/`).

## What This Repo Does

It walks through building a Kage language server (`kage-lsp`) that editors can use for `.kage` files, including:

- LSP lifecycle and document synchronization
- Real Kage compiler diagnostics via `ebiten.NewShader()`
- Hover, completion, snippets, and signature help
- Go-to-definition, document symbols, references, and rename
- Scope-aware symbol resolution and type inference for `:=`
- Formatting (`gofmt`-style) with `//kage:unit` directive preservation
- Code actions, semantic tokens, document highlight, and folding ranges
- Neovim integration/config examples, packaging assets, and docs

> **Note:** Steps 11–17 are implemented as standalone steps in this repo (each with its own feature source file). Inlay hints (step 15) are stubbed because this tutorial uses `glsp` v0.2.2 (LSP 3.16). See `15-inlay-hints/README.md`.

## Step Inventory (24 Steps)

| Step | Directory | Key files / additions | What it adds |
|------|-----------|-----------------------|--------------|
| 01 | `01-project-setup` | `go.mod`, `README.md` | Go module setup |
| 02 | `02-minimal-server` | `main.go` | Minimal LSP server (`initialize` / `shutdown`) |
| 03 | `03-doc-sync-diagnostics` | `analyzer.go` | Document sync + basic diagnostics |
| 04 | `04-real-compiler-validation` | `analyzer.go` (updated) | Real compiler validation with `ebiten.NewShader()` |
| 05 | `05-hover-completion-snippets` | `builtins.go` | Hover, completion, swizzles, snippets |
| 06 | `06-goto-definition-doc-symbols` | `symbols.go` | Go-to-definition and document symbols |
| 07 | `07-scope-aware-resolution` | `symbols.go` (updated) | Function-scoped resolution (params/locals shadow uniforms) |
| 08 | `08-type-inference` | `inference.go`, `formatting.go` | Recursive AST type inference for `:=` + formatting |
| 09 | `09-code-formatting` | (same feature set as 08) | Formatting step/checkpoint (`gofmt` + `//kage:unit` preservation) |
| 10 | `10-rename-symbol` | `rename.go` | Scope-aware AST rename |
| 11 | `11-find-references` | `references.go` | Find all references (scope-aware) |
| 12 | `12-code-actions` | `codeactions.go` | Code actions / quick fixes |
| 13 | `13-signature-help` | `signature.go` | Signature help (parameter hints) |
| 14 | `14-semantic-tokens` | `semantictokens.go` | Semantic token highlighting |
| 15 | `15-inlay-hints` | `inlayhints.go` | Inlay hints for `:=` types (stubbed; needs LSP 3.17 / glsp upgrade) |
| 16 | `16-document-highlight` | `highlight.go` | Document highlight (read/write occurrences) |
| 17 | `17-folding-ranges` | `folding.go` | Folding ranges (functions, blocks, comments) |
| 18 | `18-unit-testing` | `lsp_test.go` | Table-driven unit tests |
| 19 | `19-packaging-distribution` | `.github/workflows/release.yml`, `ftdetect/`, `lsp/` | Packaging/distribution assets and Neovim plugin files |
| 20 | `20-neovim-integration` | `init.lua` | Neovim integration example (`lazy.nvim`) |
| 21 | `21-complete-project` | all project files combined | Complete working project (recommended starting point) |
| 22 | `22-readme-docs` | `README.md` | Documentation-focused snapshot |
| 23 | `23-license` | `LICENSE` | Apache-2.0 license snapshot |
| 24 | `24-troubleshooting` | `TROUBLESHOOTING.md` | Troubleshooting guide snapshot |

## Quick Start (Recommended: Complete Project)

### Prerequisites

- Go 1.23+
- Linux graphics/X11 dev packages (required by Ebitengine build dependencies)

**Arch Linux**
```bash
sudo pacman -S base-devel libx11 libxcursor libxrandr libxinerama libxi mesa libxxf86vm
```

**Ubuntu/Debian**
```bash
sudo apt-get install -y libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libgl1-mesa-dev libxxf86vm-dev
```

### Build

```bash
cd 21-complete-project
go mod tidy
go build -o kage-lsp .
./kage-lsp --version
```

Expected output:
```text
kage-lsp 0.1.0
```

## Run Tests

Unit tests are in step 18:

```bash
cd 18-unit-testing
go mod tidy
go test -v ./...
```

## Neovim Integration

The repo includes Neovim integration examples:

- `20-neovim-integration/init.lua` — full `lazy.nvim` setup with inlay hints, folding, highlights
- `21-complete-project/ftdetect/kage.lua` — filetype detection
- `21-complete-project/lsp/kage_lsp.lua` — native Neovim 0.11+ LSP config

### Minimal Setup

```lua
{
  "youruser/kage-lsp",
  ft = "kage",
  config = function()
    vim.treesitter.language.register("go", "kage")
    vim.lsp.enable("kage_lsp")
  end,
}
```

### Testing Individual Tutorial Steps (01–17)

Each step directory (`01-project-setup` through `17-folding-ranges`) includes an `init.lua` for loading **that specific step** as a LazyVim plugin.

**Pattern** (e.g., step 03):
```lua
-- ~/.config/nvim/lua/plugins/kage-lsp.lua
return {
  dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/03-doc-sync-diagnostics",
  ft = "kage",
  config = function()
    vim.treesitter.language.register("go", "kage")
    vim.lsp.enable("kage_lsp")
  end,
}
```

**To test:**
1. Build the step's binary: `cd 03-doc-sync-diagnostics && go mod tidy && go build -o kage-lsp . && cp kage-lsp ~/.local/bin/`
2. Point your LazyVim config to that step's directory (as above)
3. Restart Neovim (`:restart`) and open a `.kage` file

> **Note:** Steps 01–17 are incremental — each adds one feature but lacks later ones. For a fully-featured LSP, use **20-neovim-integration** or **21-complete-project**.

## Architecture Highlights

- **Real compiler diagnostics**: Uses `ebiten.NewShader()` to validate Kage shaders (not just regex checks)
- **AST-based analysis**: Uses Go's parser/AST (`go/parser`, `go/ast`) because Kage syntax is Go-like
- **Scope-aware resolution**: Function parameters and local `:=` variables shadow top-level declarations
- **Type inference**: Infers common Kage types (`float`, `vec2`, `vec3`, `vec4`, etc.) for `:=` bindings
- **Safe rename/references**: AST-based symbol handling avoids incorrect matches (e.g. vector swizzles like `.x`)
- **Protocol target**: Built around `glsp` v0.2.2 (LSP 3.16-era API); inlay hints are intentionally stubbed

## Complete Project Layout (`21-complete-project/`)

```text
21-complete-project/
├── analyzer.go          # ebiten.NewShader() diagnostics + debounce/validation logic
├── builtins.go          # Kage builtins, keywords, snippets, hover/completion data
├── codeactions.go       # Code actions / quick fixes
├── folding.go           # Folding ranges
├── formatting.go        # Formatting with //kage:unit preservation
├── highlight.go         # Document highlight
├── inference.go         # AST-based type inference for :=
├── inlayhints.go        # Inlay hints (stubbed for LSP 3.16/glsp v0.2.2)
├── main.go              # LSP entry point and handler registration
├── references.go        # Find references
├── rename.go            # Scope-aware rename
├── semantictokens.go    # Semantic tokens
├── signature.go         # Signature help
├── symbols.go           # Symbol extraction / definition / document symbols
├── ftdetect/kage.lua    # Neovim filetype detection
├── lsp/kage_lsp.lua     # Native Neovim 0.11+ LSP config
├── init.lua             # Neovim integration example
├── go.mod / go.sum      # Module definition
├── README.md            # Project snapshot README
├── LICENSE              # Apache-2.0
└── TROUBLESHOOTING.md   # Troubleshooting guide
```

## Notes

- Steps are intentionally incremental; each step adds code on top of previous ones, and `21-complete-project/` contains the full combined implementation.
- Step 15 includes an `inlayhints.go` implementation, but it is stubbed due to `glsp` v0.2.2 / LSP 3.16 limitations (see `15-inlay-hints/README.md`).
- The module path in `go.mod` is currently `github.com/youruser/kage-lsp` (tutorial placeholder). Update if publishing.

## Troubleshooting

See `24-troubleshooting/TROUBLESHOOTING.md` for common issues:
- Linux build errors (missing X11/OpenGL dev packages)
- LSP JSON-RPC/stdout issues
- Neovim attachment/config problems
- Inlay hint limitations (stubbed in this tutorial)

## License

Apache-2.0. See `LICENSE` (repo root snapshot in `23-license/`) and `21-complete-project/LICENSE`.