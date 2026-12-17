#!/usr/bin/env bash
set -eu

IN_LOG="/tmp/kage-lsp.editor-to-server.log"
OUT_LOG="/tmp/kage-lsp.server-to-editor.log"

: >"$IN_LOG"
: >"$OUT_LOG"

# stdin: editor -> server
# stdout: server -> editor
tee -a "$IN_LOG" | kage-lsp "$@" | tee -a "$OUT_LOG"
