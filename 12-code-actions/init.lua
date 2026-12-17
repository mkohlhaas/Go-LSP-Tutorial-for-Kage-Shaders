-- 12-code-actions/init.lua
-- LazyVim plugin spec for 12-code-actions

return {
  dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/12-code-actions",
  ft = "kage",
  config = function()
    -- Reuse Go Treesitter grammar for Kage syntax highlighting
    vim.treesitter.language.register("go", "kage")

    -- Enable the language server (Neovim 0.11+)
    vim.lsp.enable("kage_lsp")
  end,
}
