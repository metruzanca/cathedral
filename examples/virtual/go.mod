module github.com/metruzanca/cathedral/examples/virtual

go 1.26.0

require (
	github.com/metruzanca/gothic v0.5.1-0.20261213154914-ea289123eca4
	github.com/metruzanca/gothic/virtual v0.1.0
)

require (
	github.com/go-json-experiment/json v0.0.0-20260623181947-01eb4420fa68 // indirect
	go.lsp.dev/jsonrpc2 v1.0.1 // indirect
	go.lsp.dev/protocol v1.0.1 // indirect
	go.lsp.dev/uri v1.0.1 // indirect
)

require (
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/metruzanca/cathedral v0.0.0
)

replace github.com/metruzanca/cathedral => ../..

tool github.com/metruzanca/gothic/cmd/gothic
