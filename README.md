# pg-user-service

`pg-user-service` is a reusable Go module for PostgreSQL connection pools,
migrations, user records, and Argon2id password hashing. The Fiber/templ
administrator application is isolated in [`cmd/demo`](cmd/demo).

## Use as a library

Add a released version to another Go project:

```sh
go get github.com/whalelogic/pg-user-service@v1.0.0
```

Configure and open a database pool:

```go
ctx := context.Background()
pool, err := db.Open(ctx, db.Config{
    DSN: os.Getenv("DATABASE_URL"),
})
if err != nil {
    return err
}
defer pool.Close()

if err := db.MigrateUserSchema(ctx, pool); err != nil {
    return err
}
```

The reusable packages are:

- `config`: loads `DATABASE_URL` from the environment.
- `db`: connection pooling, health checks, transactions, and migrations.
- `models`: shared data types.
- `password`: Argon2id password hashing and verification.
- `users`: user creation, listing, password updates, and authentication.

## Library specification

### Scope and boundaries

- Packages outside `cmd/` are the reusable library surface.
- `db` provides generic PostgreSQL primitives and must not depend on HTTP,
  Fiber, templ, a particular application schema, or environment loading.
- `users`, `models`, and `password` provide optional reusable user-account
  features and must remain separate from the generic `db` package.
- `cmd/demo` is an example consumer only. Its web UI, static assets, and
  development dependencies are not required by projects importing the library.

### Supported database capabilities

The library will provide and maintain:

- Connection-pool configuration, opening, health checks, and lifecycle support.
- Context-aware transactions, including configurable transaction options.
- Ordered SQL migrations with locking and applied-migration tracking.
- PostgreSQL error classification for common constraint failures.
- Reusable pagination and query helpers where they have no application-specific
  assumptions.

Migration tracking should include a checksum for each applied file so modified
migrations are detected before environments drift.

### API and security requirements

- Exported functions, types, and behavior are a supported public contract.
- All database operations accept `context.Context` and return actionable errors.
- The library must never log credentials, plaintext passwords, or password
  hashes.
- Password helpers use Argon2id and store hashes only.
- Application configuration is supplied explicitly through typed values; the
  library must not require a web framework or a specific deployment runtime.

### Testing and releases

- Unit tests cover validation, error handling, and public package behavior.
- Integration tests run against PostgreSQL and cover migrations, transactions,
  constraints, and PostgreSQL-specific types.
- CI runs root-module tests, demo-module tests, vulnerability scanning, and
  integration tests before release.
- Releases follow semantic versioning. Use `v0.x` while the public API evolves;
  publish `v1.0.0` once the core API is stable. Breaking exported-API changes
  require a new major version.

## Demo application

The demo is intentionally separate from the library and has its own Go module,
web dependencies, templates, and Docker Compose configuration.

```sh
docker compose -f cmd/demo/docker-compose.yml up -d
cp .env.example .env
# Set DATABASE_URL in .env to match your PostgreSQL instance.
source .env
cd cmd/demo
npm install
npm run build:css
go run .
```

The demo provides an unauthenticated user administration page at `/users`.
It is an example integration, not a dependency of consuming projects.
`npm run build:css` generates a minified stylesheet at `static/css/app.css`,
which the Go binary embeds and serves locally. Run `npm run watch:css` while
developing templates.

## TODO

- [x] Load `DATABASE_URL` through a typed configuration package and provide
  `.env.example`; `.env` is ignored so credentials are never committed.
- [ ] Require administrator authentication before allowing access to `/users`
  and other admin routes.
