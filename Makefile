.PHONY: dev up down logs api web migrate-up migrate-down seed test lint fmt progress-all progress-phase0 progress-phase1

dev: up

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

api:
	cd apps/api && go run ./cmd/api

web:
	cd apps/web && npm run dev

migrate-up:
	migrate -path apps/api/migrations -database "mysql://autoservice:autoservice_password@tcp(localhost:3306)/autoservice_saas?multiStatements=true" up

migrate-down:
	migrate -path apps/api/migrations -database "mysql://autoservice:autoservice_password@tcp(localhost:3306)/autoservice_saas?multiStatements=true" down 1

seed:
	cd apps/api && go run ./cmd/seed

test:
	cd apps/api && go test ./...
	cd apps/web && npm test -- --runInBand

lint:
	cd apps/api && go vet ./...
	cd apps/web && npm run lint

fmt:
	cd apps/api && gofmt -w .
	cd apps/web && npm run format

progress-all:
	powershell -NoProfile -Command "Get-Content -LiteralPath 'progress/all.md'"

progress-phase0:
	powershell -NoProfile -Command "Get-Content -LiteralPath 'progress/phase0.md'"

progress-phase1:
	powershell -NoProfile -Command "Get-Content -LiteralPath 'progress/phase1.md'"
