# Cathedral

Cathedral is the reference host for [gothic](https://github.com/metruzanca/gothic).
It is the smallest honest way to run a gothic app without Laravel: the chi
server, middleware, sessions, auth, health checks, HTTP helpers, test server,
and examples. It is not a competing framework.

## Modules

| Module | Path | Package |
|---|---|---|
| Core | `github.com/metruzanca/cathedral` | `cathedral` |
| Sessions | `github.com/metruzanca/cathedral/session` | `session` |
| Auth | `github.com/metruzanca/cathedral/auth` | `auth` |

The root module requires a gothic pseudo-version. The example modules and
`auth` pin gothic too, so a clean clone builds without a sibling checkout.
To develop against a local gothic, add a replace per module:

```sh
go mod edit -replace=github.com/metruzanca/gothic=../gothic
```

Import core gothic as `gothic`:

```go
import "github.com/metruzanca/gothic"
```

gothic owns the model, view, client runtime, and rendering. Cathedral owns
routing, middleware, sessions, auth, CSRF, health, and the HTML shell. Do not
add server code to gothic.

## Conventions

- `cathedral.Server` is the host. `MountApp` renders the document and injects
  the client config and CSRF token. `cathedral.WriteDocument` does the same for
  a host that renders the document directly.
- `gothicest.NewTestServer` takes any `http.Handler`, so tests in this module
  can use it without an import cycle. Root tests run in `package cathedral`.
- Generated procedure registrars accept `gothic.ProcedureRegistrar`; a
  `*cathedral.Server` satisfies it.
- Examples under `examples/` are the documentation. Keep them working and
  pinned.

## Verification

```sh
mise run check
```

The task formats with goimports, lints every module, builds, vets, and tests
the root and each submodule. CI runs the same checks without rewriting files.

## Repositories

- [gothic](https://github.com/metruzanca/gothic): the UI layer and compiler.
- [laravel-gothic](https://github.com/metruzanca/laravel-gothic): the Laravel Go
  integration.
- [gothic.run](https://github.com/metruzanca/gothic.run): the documentation
  site.

## Releases

Tags are `vX.Y.Z` for core, `session/vX.Y.Z`, and `auth/vX.Y.Z`. Releases are
initiated by the user only. Tag core first when core changes.
