-- 06-goto-definition-doc-symbols/init.lua
-- LazyVim plugin spec for 06-goto-definition-doc-symbols

return {
  dir = "/home/schmidh/Gitrepos/Go-LSP-Tutorial-for-Kage-Shaders/06-goto-definition-doc-symbols",
  ft = "kage",
  config = function()
    -- Reuse Go Treesitter grammar for Kage syntax highlighting
    vim.treesitter.language.register("go", "kage")

    -- Enable the language server (Neovim 0.11+)
    vim.lsp.enable("kage_lsp")
  end,
}
