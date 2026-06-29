.PHONY: build run test clean dev

BINARY=citizen-portal-go

build:
	go build -o bin/$(BINARY) ./cmd/server

run:
	DATABASE_URL="postgres://portal_user:portal_dev_pass@localhost:5432/portal_ciudadano_go?sslmode=disable" \
	JWT_SECRET="dev-secret-change-in-prod" \
	go run ./cmd/server

dev:
	DATABASE_URL="postgres://portal_user:portal_dev_pass@localhost:5432/portal_ciudadano_go?sslmode=disable" \
	JWT_SECRET="dev-secret-change-in-prod" \
	air

test:
	go test -v -count=1 ./...

test-race:
	go test -race -count=1 ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t $(BINARY) .

.PHONY: bin
bin: build
	@echo "Binary: bin/$(BINARY)"
	@ls -lh bin/$(BINARY)
