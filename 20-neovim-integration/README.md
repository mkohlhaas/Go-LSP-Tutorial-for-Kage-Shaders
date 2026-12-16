# 20-neovim-integration

Complete **LazyVim** configuration for the Kage LSP with inlay hints, folding, document highlights, and syntax highlighting.

## Prerequisites

- Neovim ≥ 0.11 (for `vim.lsp.enable` API)
- LazyVim
- Go ≥ 1.21 (to build the LSP)
- Treesitter with Go parser (`:TSInstall go`)

## Build the LSP

```bash
cd 20-neovim-integration
go mod tidy
go build -o kage-lsp .
```

Install the binary somewhere in your `$PATH`:

```bash
cp kage-lsp ~/.local/bin/   # or /usr/local/bin, etc.
```

Verify:

```bash
kage-lsp --version
# kage-lsp 0.1.0
```

## LazyVim Setup

Create `~/.config/nvim/lua/plugins/kage-lsp.lua`:

```lua
return {
  dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/20-neovim-integration",
  ft = "kage",
  config = function()
    -- Reuse Go Treesitter grammar for Kage syntax highlighting
    vim.treesitter.language.register("go", "kage")

    -- Enable the language server (Neovim 0.11+)
    vim.lsp.enable("kage_lsp")
  end,
}
```

Restart Neovim (`:restart`) and open a `.kage` file.

## Manual Setup (without LazyVim plugin spec)

If you prefer not to use a plugin spec, add this to your `init.lua` or `lsp.lua`:

```lua
-- Filetype detection
vim.filetype.add({ extension = { kage = "kage" } })

-- Syntax highlighting via Go treesitter
vim.treesitter.language.register("go", "kage")

-- LSP configuration
vim.lsp.config("kage_lsp", {
  cmd = { "kage-lsp" },
  filetypes = { "kage" },
  root_markers = { "go.mod", ".git" },
})
vim.lsp.enable("kage_lsp")
```

## Features

| Capability | Method | Keybinding (LazyVim defaults) |
|------------|--------|-------------------------------|
| Diagnostics | `textDocument/publishDiagnostics` | Auto (sign column, virtual text) |
| Hover | `textDocument/hover` | `K` |
| Completion | `textDocument/completion` | `<C-Space>` / auto (trigger: `.`) |
| Go to Definition | `textDocument/definition` | `gd` |
| Document Symbols | `textDocument/documentSymbol` | `<leader>ss` |
| Formatting | `textDocument/formatting` | `<leader>cf` / `=` |
| Rename | `textDocument/rename` | `<leader>cr` |
| Prepare Rename | `textDocument/prepareRename` | Auto |
| Inlay Hints | `textDocument/inlayHint` | Auto-enabled on attach |
| Folding | `textDocument/foldingRange` | `zc`/`zo` (LSP-powered) |
| Document Highlight | `textDocument/documentHighlight` | Auto on `CursorHold` |

## Included Enhancements

The plugin spec automatically enables on `LspAttach`:

- **Inlay hints** — type hints, parameter names
- **LSP-powered folding** — `foldmethod=expr` with `vim.lsp.foldexpr()`
- **Document highlights** — references under cursor highlighted on `CursorHold`

## Troubleshooting

### LSP not starting
```vim
:LspInfo
```
Check that `kage_lsp` appears with `cmd = { "kage-lsp" }` and the binary is in PATH.

### No syntax highlighting
```vim
:TSInstall go
:TSEnable highlight
```
Kage reuses the Go Treesitter grammar.

### Inlay hints not showing
```vim
:lua vim.lsp.inlay_hint.enable(true)
```
Or check `:LspInfo` → capabilities → `inlayHintProvider`.

### Logs
The LSP writes to `/tmp/kage-lsp.log`:

```bash
tail -f /tmp/kage-lsp.log
```

## Project Structure

```
20-neovim-integration/
├── main.go           # LSP server entry point
├── analyzer.go       # Kage analysis & diagnostics
├── builtins.go       # Built-in types & functions
├── completion.go     # Completion provider
├── formatting.go     # Formatting handler
├── hover.go          # Hover provider
├── inference.go      # Type inference
├── rename.go         # Rename/refactor
├── symbols.go        # Document symbols
├── init.lua          # LazyVim plugin spec (this directory)
├── go.mod / go.sum   # Go dependencies
└── README.md         # This file
```

## License

Part of the Go-LSP-Tutorial-for-Kage-Shaders series.