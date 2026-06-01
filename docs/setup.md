# Setup

## Docker Development

```bash
cp .env.example .env
make up
```

Open:

- http://localhost:3000
- http://localhost:3000/health
- http://localhost:8080/health

## Local API Development

```bash
docker compose up mysql redis
cd apps/api
go run ./cmd/api
```

## Local Web Development

```bash
cd apps/web
npm install
npm run dev
```

## Migrations

This project uses `golang-migrate`.

```bash
make migrate-up
make migrate-down
```

Phase 0 intentionally avoids business tables. Phase 1 starts core domain migrations after glossary review.
