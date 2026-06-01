# VPS Deployment Without Docker

## Goal

Deploy the SaaS on a single VPS without Docker using native Linux services.

This architecture is suitable for an early production or staging environment where simplicity matters more than orchestration.

## Target Architecture

```text
Internet
  |
  v
Nginx :80/:443
  |----------------------|
  v                      v
Go API :8080             Next.js Web :3000
  |                      |
  |                      v
  |                 Next standalone runtime
  |
  |----------|
  v          v
MySQL 8      Redis 7
localhost    localhost
```

## VPS Layout

```text
/opt/autoservice/
  api/
    autoservice-api
    .env
  web/
    server.js
    .next/
    public/
    .env
  releases/
  backups/
```

Run services as a non-root Linux user:

```text
autoservice
```

## Native Services

- `nginx`
- `mysql`
- `redis-server`
- `autoservice-api.service`
- `autoservice-web.service`

## Network Policy

Expose publicly:

- `80`
- `443`

Keep local only:

- API `8080`
- Web `3000`
- MySQL `3306`
- Redis `6379`

## Install Server Packages

```bash
sudo apt update
sudo apt install -y nginx mysql-server redis-server curl unzip
```

Build tools can live on the VPS for a manual setup, but CI-built artifacts are preferred later:

```bash
sudo apt install -y golang nodejs npm
```

## Database Setup

```sql
CREATE DATABASE autoservice_saas CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'autoservice'@'localhost' IDENTIFIED BY 'change_this_password';
GRANT ALL PRIVILEGES ON autoservice_saas.* TO 'autoservice'@'localhost';
FLUSH PRIVILEGES;
```

API production env:

```bash
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=autoservice
DB_PASSWORD=change_this_password
DB_NAME=autoservice_saas
REDIS_ADDR=127.0.0.1:6379
```

## Build API

```bash
cd apps/api
go mod tidy
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o autoservice-api ./cmd/api
```

Deploy:

```bash
sudo mkdir -p /opt/autoservice/api
sudo cp autoservice-api /opt/autoservice/api/autoservice-api
sudo cp .env.production /opt/autoservice/api/.env
sudo chown -R autoservice:autoservice /opt/autoservice/api
```

## Build Web

```bash
cd apps/web
npm install
NEXT_PUBLIC_API_URL=https://api.example.com npm run build
```

Deploy:

```bash
sudo mkdir -p /opt/autoservice/web
sudo cp -r .next/standalone/* /opt/autoservice/web/
sudo mkdir -p /opt/autoservice/web/.next
sudo cp -r .next/static /opt/autoservice/web/.next/static
sudo cp -r public /opt/autoservice/web/public
sudo cp .env.production /opt/autoservice/web/.env
sudo chown -R autoservice:autoservice /opt/autoservice/web
```

## Migrations

```bash
migrate -path apps/api/migrations \
  -database "mysql://autoservice:change_this_password@tcp(127.0.0.1:3306)/autoservice_saas?multiStatements=true" \
  up
```

## systemd

```bash
sudo cp infra/vps/systemd/autoservice-api.service /etc/systemd/system/autoservice-api.service
sudo cp infra/vps/systemd/autoservice-web.service /etc/systemd/system/autoservice-web.service
sudo systemctl daemon-reload
sudo systemctl enable autoservice-api autoservice-web
sudo systemctl start autoservice-api autoservice-web
```

Logs:

```bash
sudo journalctl -u autoservice-api -f
sudo journalctl -u autoservice-web -f
```

## Nginx

Recommended split subdomains:

- `https://api.example.com` -> Go API
- `https://app.example.com` -> Next.js Web

```bash
sudo cp infra/vps/nginx/autoservice.conf /etc/nginx/sites-available/autoservice.conf
sudo ln -s /etc/nginx/sites-available/autoservice.conf /etc/nginx/sites-enabled/autoservice.conf
sudo nginx -t
sudo systemctl reload nginx
```

## TLS

```bash
sudo apt install -y certbot python3-certbot-nginx
sudo certbot --nginx -d app.example.com -d api.example.com
```

## Release Flow

1. Build API binary.
2. Build Next standalone app.
3. Upload artifacts to `/opt/autoservice/releases/{timestamp}`.
4. Stop API and Web services.
5. Swap current files.
6. Run migrations.
7. Start services.
8. Check health.

Health check:

```bash
curl https://api.example.com/health
```

## Backups

Minimum backup:

```bash
mysqldump -u autoservice -p autoservice_saas | gzip > /opt/autoservice/backups/autoservice_$(date +%F).sql.gz
```

Keep at least 7 daily backups and copy backups outside the VPS when possible.

## Production Notes

- Do not run API or Web as root.
- Keep `.env` readable only by the `autoservice` user.
- Use `APP_ENV=production`.
- Keep MySQL and Redis bound to localhost.
- Add monitoring for disk, memory, service status, and TLS expiry.
- Add CI/CD after the manual VPS flow is proven.
