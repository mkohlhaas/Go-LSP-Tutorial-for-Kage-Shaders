-- ~/.config/nvim/init.lua (or lazy.nvim plugin spec)

-- Using lazy.nvim
return {
  "youruser/kage-lsp",
  ft = "kage",
  config = function()
    -- Reuse Go Treesitter grammar for syntax highlighting
    vim.treesitter.language.register("go", "kage")

    -- Enable the language server
    vim.lsp.enable("kage_lsp")
  end,
}

-- Manual init.lua alternative:
-- vim.filetype.add({ extension = { kage = "kage" } })
-- vim.treesitter.language.register("go", "kage")
-- vim.lsp.config("kage_lsp", {
--   cmd = { "kage-lsp" },
--   filetypes = { "kage" },
--   root_markers = { "go.mod", ".git" },
-- })
-- vim.lsp.enable("kage_lsp")

-- Full LspAttach enhancements:
vim.api.nvim_create_autocmd("LspAttach", {
  callback = function(args)
    local client = vim.lsp.get_client_by_id(args.data.client_id)
    if not client or client.name ~= "kage_lsp" then return end

    if client:supports_method("textDocument/inlayHint") then
      vim.lsp.inlay_hint.enable(true, { bufnr = args.buf })
    end

    if client:supports_method("textDocument/foldingRange") then
      local win = vim.api.nvim_get_current_win()
      vim.wo[win][0].foldmethod = "expr"
      vim.wo[win][0].foldexpr = "v:lua.vim.lsp.foldexpr()"
    end

    if client:supports_method("textDocument/documentHighlight") then
      local group = vim.api.nvim_create_augroup("kage_lsp_highlight", { clear = false })
      vim.api.nvim_clear_autocmds({ buffer = args.buf, group = group })
      vim.api.nvim_create_autocmd({ "CursorHold", "CursorHoldI" }, {
        buffer = args.buf, group = group, callback = vim.lsp.buf.document_highlight
      })
      vim.api.nvim_create_autocmd({ "CursorMoved", "CursorMovedI" }, {
        buffer = args.buf, group = group, callback = vim.lsp.buf.clear_references
      })
    end
  end,
})
