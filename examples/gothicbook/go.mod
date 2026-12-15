module github.com/metruzanca/cathedral/examples/gothicbook

go 1.26.0

require (
	github.com/metruzanca/gothic v0.5.1-0.20261213175936-9c7067b1c1ff
	github.com/metruzanca/gothic/ui v0.4.0
)

require (
	github.com/go-json-experiment/json v0.0.0-20260623181947-01eb4420fa68 // indirect
	go.lsp.dev/jsonrpc2 v1.0.1 // indirect
	go.lsp.dev/protocol v1.0.1 // indirect
	go.lsp.dev/uri v1.0.1 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

require (
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/metruzanca/cathedral v0.0.0
)

replace github.com/metruzanca/cathedral => ../..

tool github.com/metruzanca/gothic/cmd/gothic

replace github.com/metruzanca/gothic => ../../../gothic

replace github.com/metruzanca/gothic/ui => ../../../gothic/ui
