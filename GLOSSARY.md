# Cathedral

Cathedral is the reference host for gothic. This glossary fixes the language used
to describe the server, sessions, and auth that live here. The view, component,
and rendering terms live in [gothic's glossary](https://github.com/metruzanca/gothic/blob/main/GLOSSARY.md).

## Host

**Server**:
The chi-based host that mounts apps, serves framework assets, and runs the
middleware chain.
_Avoid_: Framework, backend, service

**Server scope**:
A child server mounted below a URL prefix, with its own procedures, document
defaults, and middleware.
_Avoid_: Scope (alone), sub-app, namespace

**App mount**:
Registering an application on the server at a path so it serves that path and
its descendants.
_Avoid_: Attach, bind, deploy

**Procedure**:
A server function declared on the application's `Procedures` interface and
registered on the server or a scope.
_Avoid_: Endpoint, API method, action

**Middleware**:
A function that wraps a handler and runs before or after it.
_Avoid_: Filter, interceptor

**Asset**:
An in-memory file served with a content type, ETag, and cache headers.
_Avoid_: Static file, public file

**Health check**:
An opt-in liveness or readiness endpoint that reports whether the process can
serve traffic.
_Avoid_: Ping, heartbeat

**CSRF token**:
A signed token that a state-changing request must carry, bound to the visitor's
session.
_Avoid_: Nonce, form key

## Authentication

**Account**:
A local user of one application, with an optional unique email.
_Avoid_: User, member, login

**Identity**:
A link from an Account to an external Provider, keyed by provider and subject.
_Avoid_: Social login, provider account, profile

**Link**:
The explicit act of attaching an Identity to the signed-in Account.
_Avoid_: Connect account, merge accounts, auto-link

**Credential**:
A secret that authenticates an Account, such as a password or an API key.
_Avoid_: Login, token, secret

**API key**:
A scoped Credential for programmatic requests, sent as a Bearer token.
_Avoid_: Token (alone), access key

**Guard**:
Middleware that establishes the Principal for a request from one transport.
_Avoid_: Strategy, auth middleware

**Principal**:
The Account authenticated for one request, with its scopes and method.
_Avoid_: Current user, session user

**Provider**:
An external identity service such as Google, GitHub, or Bluesky.
_Avoid_: IdP, identity source, auth provider

**Server session**:
Server-side state referenced by a signed cookie that keeps a browser signed in.
_Avoid_: Cookie, login state, auth session

**Store**:
A storage implementation of the auth interfaces, such as SQLiteStore.
_Avoid_: Provider, repository, adapter
