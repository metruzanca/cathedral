module github.com/metruzanca/cathedral/examples/virtual

go 1.26.0

require (
	github.com/metruzanca/gothic v0.5.1-0.20261211202829-ba62597d181d
	github.com/metruzanca/gothic/virtual v0.1.0
)

require (
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/metruzanca/cathedral v0.0.0
)

replace github.com/metruzanca/gothic => ../../../gothic

replace github.com/metruzanca/gothic/virtual => ../../../gothic/virtual

replace github.com/metruzanca/cathedral => ../..
