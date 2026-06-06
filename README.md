# CVForge AI Backend

Go backend scaffold for the AI CV Builder PRD.

## Structure

```txt
cmd/
  api/                  API entrypoint
  seed/                 Seed entrypoint
internal/
  config/               Environment config
  database/             PostgreSQL pool and generated sqlc package
  domain/               Domain DTOs, service contracts, business boundaries
  middleware/           Auth and request context
  platform/             Reusable HTTP and transaction utilities
  response/             Standard JSON response and error codes
  server/               Router and HTTP server bootstrap
  validation/           Request validation wrapper
pkg/
  ai/                   AI provider contract and mock provider
  jwt/                  JWT signing/parsing
  password/             bcrypt helpers
  slug/                 Slug helpers
queries/                sqlc queries by module
migrations/             golang-migrate migrations
seeds/                  SQL seed data
```

## Local Setup

1. Copy `.env.example` to `.env` and set secrets.
2. Start PostgreSQL:

```sh
make docker-up
```

3. Run migrations:

```sh
make migrate-up
```

4. Generate SQL code:

```sh
make sqlc
```

5. Seed demo data:

```sh
make seed
```

6. Run API:

```sh
make run
```

Health check:

```sh
curl http://localhost:8080/api/v1/health
```

## Design Notes

The project is split by domain and keeps implementation details behind service/repository contracts. SQL stays in `queries/` for `sqlc`, while request/response models live in `internal/domain/*` so handlers, services, and tests can reuse a stable shape.

Private CVs can be exported in bulk with `POST /api/v1/cvs/export-pdf`. The request body accepts `cvIds` and the response is a ZIP archive containing one PDF per CV.

AI review is intentionally provider-based. The mock provider can be used while building the core backend, then swapped for OpenAI or another provider without changing the review service contract.
