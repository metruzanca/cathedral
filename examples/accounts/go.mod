module github.com/metruzanca/cathedral/examples/accounts

go 1.26.0

require (
	github.com/metruzanca/gothic v0.6.1-0.20261216155753-76e606fe8084
	modernc.org/sqlite v1.61.0
)

require (
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

require (
	github.com/coreos/go-oidc/v3 v3.22.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/go-jose/go-jose/v4 v4.1.8 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/metruzanca/cathedral v0.0.0
	github.com/metruzanca/cathedral/auth v0.0.0
	github.com/metruzanca/cathedral/session v0.0.0
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	modernc.org/libc v1.79.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace github.com/metruzanca/gothic/session => ../../session

replace github.com/metruzanca/gothic/auth => ../../auth

replace github.com/metruzanca/cathedral => ../..

replace github.com/metruzanca/cathedral/auth => ../../auth

replace github.com/metruzanca/cathedral/session => ../../session

tool github.com/metruzanca/gothic/cmd/gothic
