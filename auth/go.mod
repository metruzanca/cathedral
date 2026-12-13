module github.com/metruzanca/cathedral/auth

go 1.26.0

require (
	github.com/coreos/go-oidc/v3 v3.22.0
	github.com/metruzanca/cathedral v0.0.0-00010101000000-000000000000
	github.com/metruzanca/cathedral/session v0.0.0
	github.com/metruzanca/gothic v0.5.1-0.20261213154914-ea289123eca4
	golang.org/x/crypto v0.58.0
	golang.org/x/oauth2 v0.38.0
	modernc.org/sqlite v1.61.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/go-jose/go-jose/v4 v4.1.8 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sys v0.49.0 // indirect
	modernc.org/libc v1.79.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace github.com/metruzanca/cathedral => ..

replace github.com/metruzanca/cathedral/session => ../session
