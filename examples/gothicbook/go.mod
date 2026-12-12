module github.com/metruzanca/cathedral/examples/gothicbook

go 1.26.0

require (
	github.com/metruzanca/gothic v0.5.1-0.20261211202829-ba62597d181d
	github.com/metruzanca/gothic/ui v0.4.0
)

require (
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/metruzanca/cathedral v0.0.0
)

// Local development builds against this checkout. The Railway build drops
// these replaces and fetches the core and UI modules at the deployed commit.
// See railpack.json and README.md.
replace github.com/metruzanca/gothic => ../../../gothic

replace github.com/metruzanca/gothic/ui => ../../../gothic/ui

replace github.com/metruzanca/gothic/browser => ../../../gothic/browser

replace github.com/metruzanca/cathedral => ../..
