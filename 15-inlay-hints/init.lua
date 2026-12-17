-- 15-inlay-hints/init.lua
-- LazyVim plugin spec for 15-inlay-hints

return {
  dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/15-inlay-hints",
  ft = "kage",
  config = function()
    -- Reuse Go Treesitter grammar for Kage syntax highlighting
    vim.treesitter.language.register("go", "kage")

    -- Enable the language server (Neovim 0.11+)
    vim.lsp.enable("kage_lsp")
  end,
}
