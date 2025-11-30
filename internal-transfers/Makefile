PHONY_TARGETS := db-up db-down db-logs run tidy test

.PHONY: $(PHONY_TARGETS)

db-up:
	docker compose up -d

db-down:
	docker compose down

db-logs:
	docker compose logs -f db

run:
	go run ./...

tidy:
	go mod tidy

test:
	go test ./...
