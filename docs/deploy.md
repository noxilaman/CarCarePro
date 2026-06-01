# Deployment

## Phase 0 Deployment Goal

Phase 0 deployment should prove that the system boots, connects to managed infrastructure, and exposes health checks. It should not include business feature rollout.

For VPS deployment without Docker, use `docs/vps-no-docker-deploy.md`.

## Required Services

- API runtime for the Go service.
- Web runtime for the Next.js app.
- MySQL 8 database.
- Redis 7 instance.

## Required Environment Variables

API:

```bash
APP_ENV=production
APP_PORT=8080
DB_HOST=
DB_PORT=3306
DB_USER=
DB_PASSWORD=
DB_NAME=
REDIS_ADDR=
REDIS_PASSWORD=
REDIS_DB=0
JWT_SECRET=
ENCRYPTION_KEY=
HMAC_SECRET=
```

Web:

```bash
NEXT_PUBLIC_API_URL=https://api.example.com
```

## Pre-Deploy Checklist

1. Run backend formatting and tests.
2. Run frontend lint and build.
3. Build Docker images or native VPS artifacts.
4. Run database migrations against the target database.
5. Confirm Redis connectivity.
6. Confirm `GET /health` returns `status: ok`.
7. Confirm the web `/health` page can reach the API.

## Docker Image Builds

```bash
docker build -f infra/docker/api.Dockerfile -t autoservice-api:phase0 .
docker build -f infra/docker/web.Dockerfile -t autoservice-web:phase0 .
```

## No-Docker VPS Deployment

Use native system services and systemd when Docker is unavailable:

```text
docs/vps-no-docker-deploy.md
infra/vps/systemd/
infra/vps/nginx/
infra/vps/env/
```

## Migration Command

Use `golang-migrate` with the production MySQL DSN:

```bash
migrate -path apps/api/migrations -database "mysql://USER:PASSWORD@tcp(HOST:3306)/DB_NAME?multiStatements=true" up
```

## Health Checks

API:

```bash
curl https://api.example.com/health
```

Expected:

```json
{
  "status": "ok",
  "mysql": "ok",
  "redis": "ok"
}
```

## Production Notes

- Use managed MySQL and Redis where possible. For single-VPS deployment, bind local MySQL and Redis to localhost.
- Do not expose MySQL or Redis publicly.
- Store secrets in the deployment platform secret manager.
- Terminate TLS at the platform load balancer or reverse proxy.
- Add CI/CD only after Phase 0 builds pass locally.
