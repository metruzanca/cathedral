module github.com/metruzanca/cathedral/examples/virtual

go 1.26.0

require (
	github.com/metruzanca/gothic v0.6.1-0.20261216155753-76e606fe8084
	github.com/metruzanca/gothic/virtual v0.1.0
)

require (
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
