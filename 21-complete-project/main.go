package main

import (
	"os"
	"sync"
	"time"

	"github.com/tliron/commonlog"
	_ "github.com/tliron/commonlog/simple"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
	"github.com/tliron/glsp/server"
)

const lsName = "kage-lsp"
var version = "0.1.0"

var (
	docs           = make(map[protocol.DocumentUri]string)
	docsMu         sync.RWMutex
	debounceTimers = make(map[protocol.DocumentUri]*time.Timer)
	timerMu        sync.Mutex
	handler        protocol.Handler
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		println(lsName, version)
		return
	}

	logPath := "/tmp/kage-lsp.log"
	commonlog.Configure(2, &logPath)

	handler = protocol.Handler{
		Initialize:                 initialize,
		Initialized:                initialized,
		Shutdown:                   shutdown,
		TextDocumentDidOpen:        didOpen,
		TextDocumentDidChange:      didChange,
		TextDocumentDidClose:       didClose,
		TextDocumentHover:          kageHover,
		TextDocumentCompletion:     kageCompletion,
		TextDocumentDefinition:     kageDefinition,
		TextDocumentDocumentSymbol: kageDocumentSymbol,
		TextDocumentFormatting:     kageFormatting,
		TextDocumentPrepareRename:  kagePrepareRename,
		TextDocumentRename:         kageRename,
		TextDocumentReferences:     kageReferences,
		TextDocumentCodeAction:     kageCodeAction,
		TextDocumentSignatureHelp:  kageSignatureHelp,
		TextDocumentSemanticTokensFull: kageSemanticTokensFull,
		TextDocumentDocumentHighlight: kageDocumentHighlight,
		TextDocumentFoldingRange:   kageFoldingRange,
	}

	srv := server.NewServer(&handler, lsName, true)
	srv.RunStdio()
}

func initialize(ctx *glsp.Context, params *protocol.InitializeParams) (any, error) {
	capabilities := handler.CreateServerCapabilities()
	syncKind := protocol.TextDocumentSyncKindFull
	capabilities.TextDocumentSync = syncKind

	if capabilities.CompletionProvider != nil {
		capabilities.CompletionProvider.TriggerCharacters = []string{"."}
	}
	if capabilities.SignatureHelpProvider != nil {
		capabilities.SignatureHelpProvider.TriggerCharacters = []string{"(", ","}
	}

	fullTokens := true
	capabilities.SemanticTokensProvider = protocol.SemanticTokensOptions{
		Legend: protocol.SemanticTokensLegend{
			TokenTypes:     semanticTokenTypes,
			TokenModifiers: semanticTokenModifiers,
		},
		Full: fullTokens,
	}

	return protocol.InitializeResult{
		Capabilities: capabilities,
		ServerInfo: &protocol.InitializeResultServerInfo{
			Name:    lsName,
			Version: &version,
		},
	}, nil
}

func initialized(ctx *glsp.Context, params *protocol.InitializedParams) error { return nil }

func shutdown(ctx *glsp.Context) error {
	protocol.SetTraceValue(protocol.TraceValueOff)
	return nil
}

func didOpen(ctx *glsp.Context, params *protocol.DidOpenTextDocumentParams) error {
	docsMu.Lock()
	docs[params.TextDocument.URI] = params.TextDocument.Text
	docsMu.Unlock()
	scheduleValidation(ctx, params.TextDocument.URI, params.TextDocument.Text)
	return nil
}

func didChange(ctx *glsp.Context, params *protocol.DidChangeTextDocumentParams) error {
	for _, change := range params.ContentChanges {
		if c, ok := change.(protocol.TextDocumentContentChangeEventWhole); ok {
			docsMu.Lock()
			docs[params.TextDocument.URI] = c.Text
			docsMu.Unlock()
			scheduleValidation(ctx, params.TextDocument.URI, c.Text)
		}
	}
	return nil
}

func didClose(ctx *glsp.Context, params *protocol.DidCloseTextDocumentParams) error {
	docsMu.Lock()
	delete(docs, params.TextDocument.URI)
	docsMu.Unlock()

	timerMu.Lock()
	if t, ok := debounceTimers[params.TextDocument.URI]; ok {
		t.Stop()
		delete(debounceTimers, params.TextDocument.URI)
	}
	timerMu.Unlock()
	return nil
}

func scheduleValidation(ctx *glsp.Context, uri protocol.DocumentUri, text string) {
	timerMu.Lock()
	if t, ok := debounceTimers[uri]; ok {
		t.Stop()
	}
	debounceTimers[uri] = time.AfterFunc(150*time.Millisecond, func() {
		diagnostics := analyzeKage(uri, text)
		ctx.Notify(protocol.ServerTextDocumentPublishDiagnostics, protocol.PublishDiagnosticsParams{
			URI:         uri,
			Diagnostics: diagnostics,
		})
	})
	timerMu.Unlock()
}
