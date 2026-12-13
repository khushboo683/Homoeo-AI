.PHONY: db backend web build check

db:
	docker compose up -d db

backend:
	cd backend && go run ./cmd/api

web:
	cd web && npm run dev

build:
	cd backend && go build ./... && cd ../web && npm run build

check:
	cd backend && gofmt -l . && go vet ./...
	cd web && npx tsc --noEmit && npm run lint
