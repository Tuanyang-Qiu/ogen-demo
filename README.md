# ogen-demo

A small Go HTTP service built step by step to learn [ogen](https://github.com/ogen-go/ogen),
the tool that generates Go server code from an OpenAPI v3 spec.

## Why this repo exists

BidOne's Go services (such as `api-orders` and `api-products`)
are built with ogen. Reading them is hard at first: it is not obvious which code is
generated and which is hand-written, or what a change to `openapi.yaml` will do to the Go code.

This repo rebuilds the same pattern from zero, one small step at a time, so that each
piece can be seen in isolation before meeting it in the real services.

The layout, layering and naming copy the BidOne repos on purpose, so what is learned
here transfers directly.

## Learning goals

One goal per lesson:

1. **ogen basics** - write a spec, generate a Go server from it, and tell generated
   code apart from hand-written code.
2. **BidOne layout and layering** - structure the service like the BidOne repos
   (handler -> service -> repo, pack/unpack) and map spec fields to Go types
   (`OptString`, `OptNilString`, ...).
3. **Errors** - return the right status code for each failure (such as 404), and keep
   internal Go errors out of the response body.
4. **ogen configuration** - understand what `config.yaml` turns on or off in the
   generated code, and which settings BidOne relies on.
5. **Security** - protect endpoints with a token, and see what ogen checks and
   what is left to our own code.
6. **Client** - generate an ogen client and call one service from another, the way
   BidOne's upstream services call the downstream ones.
7. **Multi-file spec** - split a large `openapi.yaml` into several files and bundle
   them back into one before generating.
8. **BFF (backend for frontend)** - pass data between services that each have their own
   generated types for the same schema.


## How to run

Run these from the repo root in PowerShell.

Regenerate the ogen code after changing `api/openapi.yaml`:

```powershell
make ogen
```

`make ogen` only regenerates the server. Regenerate the client in `client/ogen` too:

```powershell
make ogen-client
```

Start the server on port 8080:

```powershell
go run ./cmd/server
```

Try it. Every endpoint except `/healthz` needs a token. The demo tokens are `reader`
(read only) and `writer` (read and write); see `internal/auth/auth.go`:

```powershell
Invoke-RestMethod http://localhost:8080/v1/products -Headers @{ Authorization = 'Bearer reader' }
```

```powershell
Invoke-RestMethod -Method Patch -Uri http://localhost:8080/v1/products/1 -ContentType 'application/json' -Body '{"price":4.5}' -Headers @{ Authorization = 'Bearer writer' }
```

The data lives in memory, so restarting the server resets it.

## Progress

Each step is one commit; the hash links a step to `git log`. Each line says the
problem first, then what the step did about it.

### Lesson 1 - ogen basics (done)

Uses a flat layout (`generate.go` at the root, code in `internal/oas`); Lesson 2 replaces it.

- **Step 1** `15a52c4` - ogen needs a contract to generate from: write a first
  `openapi.yaml` and a `//go:generate` line that runs ogen.
- **Step 2** `14bb2f4` (+ typo fix `d8ab92b`) - the ogen command is not installed:
  add it to `go.mod`.
- **Step 3** `e0778ad` - see what ogen produces: run `go generate ./...`; every file
  in `internal/oas` is generated, then `go mod tidy` adds the packages it imports.
- **Step 4** `a0f5a6e` - generated code only declares the `Handler` interface:
  write the product handler that implements it.
- **Step 5** `1985c9a` - nothing listens for requests yet: start an HTTP server in
  `cmd/server`.
- **Step 6** `6f6ad28` - how does a field that may be missing look in Go? Add an
  optional `description`; it becomes `OptString`.
- **Step 7** `3d06dcb` - what does a spec change cost? Add `listProducts`; the build
  breaks until the handler gets the new method.

### Lesson 2 - BidOne layout and layering (done)

- **Step 1** `7f67eae` - the flat layout does not look like the BidOne repos: move
  ogen into its own `tools/` module and generate into `internal/handler/ogen`,
  as `api-orders` does.
- **Step 2** `0c11ce8` - the generate and build commands are long to type: add
  `make ogen` and `make server`.
- **Step 3** `339b609` - one handler file does not scale to many domains: add
  `/healthz`, group operations with `x-ogen-operation-group`, one folder per domain,
  joined by `CombinedHandler`.
- **Step 4** `dbff7c5` - HTTP code, business rules and data access were mixed:
  split into handler -> service -> repo, and `pack` ogen types at the edge.
- **Step 5** `3814f58` - a partial update must tell "not sent", `null` and a value
  apart: add `PATCH /v1/products/{id}` with `OptString` / `OptNilString`,
  `unpack` and `pkg/optional`.

### Lesson 3 - Errors (done)

- **Step 1** `0a02ab0` - "product not found" answered 400 (= the request is
  malformed): change it to 404 in the spec; the handler code does not change.
- **Step 2** `d6c9904` - a second failure reason (the new name is already used)
  needs its own status: add 409. One `*Error` can no longer pick the status, so ogen
  generates `PatchProductNotFound` / `PatchProductConflict`; the service returns
  `ErrProductNameTaken` and the handler maps it.
- **Step 3** `67314bf` - what does a client get for an error we did not plan? Make
  id 13 fail like a database: the 500 body leaks an internal hostname, nothing is
  logged, and errors come in four formats.
- **Step 4** `08f99a7` - fix the leak and the missing log: a custom
  `WithErrorHandler` returns the reason for 4xx, and logs 5xx while returning only
  "Internal Server Error". The body uses the spec's `Error` schema.
- **Step 5** (no commit, skipped) - JSON bodies for unknown paths and methods via
  `WithNotFound` / `WithMethodNotAllowed`; trap: the latter also receives `OPTIONS`
  (CORS preflight). BidOne keeps the defaults.
- **Step 6** (no commit, experiment) - ogen's "convenient errors" (`NewError`,
  enabled when every operation has the same `default` response) splits errors into
  two paths and turns a missing status into 200. BidOne sets
  `convenient_errors: "off"`.
- **Step 7** `05226d3` - remove the fake database failure with `git revert` of Step 3.

### Lesson 4 - ogen configuration (done)

- **Step 1** (no commit) - where is ogen's default config? There is no default file:
  the defaults are Go code inside ogen, and without `--config` ogen looks for
  `ogen.yml` in the current folder.
- **Step 2** `23ef04d` - our generated code had client, OpenTelemetry and
  `UnimplementedHandler` that BidOne does not use: copy `config.yaml` from
  `api-orders`; 18 generated files become 13.
- **Step 3** (no commit, experiment) - the config lists the same feature under both
  `enable` and `disable`: `enable` always wins. Trap: with `ogen/unimplemented` on, a
  forgotten handler is a runtime 501, not a build error.
- **Step 4** (no commit, experiment) - `server/response/validation` checks our
  response after the handler has run: a `nil` slice or a too-long name becomes a 500
  although the data was already changed.
- **Step 5** (no commit, experiment) - `ignore_not_implemented: ["all"]` hides what
  ogen cannot generate: an XML-only `PUT` answers 405, and an `openIdConnect`
  endpoint is served without login.

### Lesson 5 - Security (done)

- **Step 1-2** `43c233c` - nothing protects the endpoints: declare a `jwtAuth` bearer
  scheme in the spec with one scope per operation (`security: []` for `/healthz`).
  ogen then generates a `SecurityHandler` interface and a scope list per operation, and
  the build breaks until `NewServer` gets one. The first `SecurityHandler` allows
  everything: ogen only checks that an `Authorization: Bearer` header exists, and
  without it answers 401 without calling our code.
- **Step 3** `18705b6` - ogen hands our code the spec's scopes (`t.Roles`) but never
  compares them: check them in `HandleJwtAuth` with the demo tokens `reader` and
  `writer`. Trap: ogen turns every security error into 401, so a missing scope must be
  mapped to 403 with `errors.Is` in the error handler.
- **Step 4** (no commit, experiment) - two scopes in one requirement
  (`[read, fullaccess]`, as BidOne writes it): OpenAPI means "all of them", BidOne
  means "any one of them". ogen only copies the list and `hasAnyScope` decides;
  switching it to "all" locks everyone out of the endpoint.
- **Step 5** (no commit, experiment) - in what order does ogen check a request? Router,
  security, path parameters, body, handler. So 401 comes before 400, a caller without
  permission gets 403 even for an id that does not exist, and a refused request never
  reaches the handler.
- **Step 6** `0722cd6` - "who is calling" and "what may they do" were mixed in one
  function: move "who" into an `auth` middleware outside ogen (as BidOne's
  `DefaultMiddleware` does) and let `SecurityHandler` only read the context. Same
  answers as Step 3. Trap: a request with the gateway header but no `Authorization`
  header is still 401, because ogen never calls our code without a Bearer header.

### Lesson 6 - Client (done)

Steps 2, 3 and 5 live in the consumer, the sibling folder `../api-agg-catalog`, which
is not committed.

- **Step 1** `6acaff6` - another service can only call us with hand-written HTTP code:
  generate a client from the same spec into `client/ogen` (not `internal/`, so other
  modules can import it), with the client-only `config.yaml` copied from `api-orders`,
  and add `make ogen-client`. `NewClient` needs a `SecuritySource` that supplies the
  token. Trap: `make ogen` does not regenerate the client.
- **Step 2** (no commit, consumer) - use the client from another module: `replace`
  points `go.mod` at `../ogen-demo`, and a small "fat client" wraps
  `ogen.ProductInvoker` behind our own `GetProductName`. A declared status (404) comes
  back as a typed value with `err == nil`; an undeclared one (400, 401) comes back as a
  Go error, `unexpected status code: 401`.
- **Step 3** (no commit, consumer) - that error hides the reason the server gave: read
  the status and the body's `message` with `errors.As` and
  `*validate.UnexpectedStatusCodeError`, as `api-exp-products-admin` does. The client
  checks only the request body: an empty `name` is stopped before it is sent, but
  `id=0` still reaches the server and gets 400.
- **Step 4** `166b0b7` - declare 401 and 403 on `getProduct`: three statuses now share
  `Error`, so the 404 type becomes `GetProductNotFound` and both the server and the
  consumer stop compiling. Trap: the compiler catches the renamed type but not the new
  ones; a declared 401 is now a typed value that falls into `default` until it gets
  its own `case`.
- **Step 5** (no commit, consumer) - test the fat client without a running server: a
  hand-written stub that embeds `ogen.ProductInvoker`, `httptest` under the real client
  (checks the `Authorization` header and an undeclared 400), and a mockery mock. Traps:
  mockery skips ogen's generated files unless `include-auto-generated: true`, and
  `testify/mock` needs another `go mod tidy`.
- **Step 6** (no commit, explanation only) - `replace` reads the producer folder as it
  is now, uncommitted changes included. BidOne consumers pin a tagged version instead
  (`api-agg-orders` on `api-orders v0.53.0`, `api-agg-products` on `v0.49.0`) and keep
  the `replace` line commented out for local work; upgrading is a commit of its own.