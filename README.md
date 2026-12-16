> **Archived:** Cathedral is no longer maintained. Gothic examples now live in
> <https://github.com/metruzanca/gothic/tree/main/examples>, and the Laravel Go
> adapter lives in
> <https://github.com/metruzanca/gothic/tree/main/laravel>. Existing pinned
> versions remain available through Go.

# Cathedral

Cathedral is the reference host for [gothic](https://github.com/metruzanca/gothic).
It is the smallest honest way to run a gothic app without Laravel: a chi server,
middleware, sessions, auth, health checks, documents, and runnable examples.

It is not a competing framework. It exists so gothic can be developed, tested,
and demonstrated without pulling in a full application framework, and so people
who want gothic without Laravel have a place to start.

For Laravel Go, use [laravel-gothic](https://github.com/metruzanca/laravel-gothic).

## Install

```sh
go get github.com/metruzanca/cathedral
```

## Quickstart

```go
// main.go
package main

import (
	"log"
	"net/http"

	"github.com/metruzanca/cathedral"
	"github.com/metruzanca/gothic"
)

func main() {
	s := cathedral.NewServer()
	RegisterProcedures(s, procedures{})
	s.MountApp("/", gothic.NewApp(Model{}))
	log.Fatal(s.ListenAndServe(":8080"))
}
```

`cathedral.Server` is the host. It owns routing, middleware, sessions, CSRF,
health checks, and the HTML shell. gothic owns the app model, the view, the
client runtime, and the DOM updates.

## Modules

| Module | Import path | Tag |
|---|---|---|
| Cathedral | `github.com/metruzanca/cathedral` | `vX.Y.Z` |
| Sessions | `github.com/metruzanca/cathedral/session` | `session/vX.Y.Z` |
| Auth | `github.com/metruzanca/cathedral/auth` | `auth/vX.Y.Z` |

Cathedral requires gothic. gothic never requires Cathedral.

### Core

```sh
go get github.com/metruzanca/cathedral
```

The chi server, `MountApp`, scoped servers and base paths, middleware, CSRF,
health and readiness endpoints, embedded assets, HTTP and error helpers,
`gothicest`, and the document defaults.

### Sessions

```sh
go get github.com/metruzanca/cathedral/session
```

Server-side sessions with a signed `HttpOnly` cookie, memory and SQL stores,
regeneration, and destruction. The module does not depend on gothic.

### Auth

```sh
go get github.com/metruzanca/cathedral/auth
```

Accounts, argon2id password credentials, server-session and API key guards,
login throttling, OAuth 2.0 and OIDC providers with explicit account linking,
and a SQLite reference store. The module owns no database: implement
`AccountStore`, `PasswordStore`, `IdentityStore`, and `APIKeyStore`, or start
from `auth.NewSQLiteStore`. The `auth/gsession` adapter connects it to the
`session` module.

## Examples

Every example is a working app. They are the documentation for the host, and
they exercise the gothic compiler end to end.

| Example | Shows |
|---|---|
| [`examples/guestbook`](examples/guestbook) | State, a typed procedure, a keyed list |
| [`examples/components`](examples/components) | Pure components |
| [`examples/nested`](examples/nested) | Nested stateful components |
| [`examples/pages`](examples/pages) | Page-scoped state and loaders |
| [`examples/todo`](examples/todo) | SQLite persistence, filters, inline editing |
| [`examples/accounts`](examples/accounts) | Sessions, CSRF, password login, API keys, OAuth |
| [`examples/router`](examples/router) | Deep links and client navigation |
| [`examples/gothicbook`](examples/gothicbook) | The headless UI kit |
| [`examples/virtual`](examples/virtual) | A 5,000 row windowed list |

Run one:

```sh
cd examples/guestbook
go run .
```

Examples with their own `go.mod` pin a gothic version, so a clean clone builds
without a sibling checkout. To develop an example against a local gothic:

```sh
cd examples/router
go mod edit -replace=github.com/metruzanca/gothic=../../../gothic
```

The three repositories are usually checked out side by side:

```
dev/
  gothic/
  cathedral/
  laravel-gothic/
```

## Development

```sh
go build ./...
go vet ./...
go test ./...
```

For the nested modules:

```sh
(cd session && go test ./...)
(cd auth && go test ./...)
(cd examples/accounts && go test ./...)
(cd examples/router && go test ./...)
(cd examples/gothicbook && go test ./...)
(cd examples/virtual && go test ./...)
```

The root module requires a gothic pseudo-version. To develop against a local
gothic checkout, add a replace:

```sh
go mod edit -replace=github.com/metruzanca/gothic=../gothic
```

## License

MIT. See [LICENSE](LICENSE).
