TEST_DATABASE_URL := postgres://foodbot:foodbot@localhost:5432/foodbot_test

.PHONY: test/up test/down test migrate deploy

# Apply migrations to the DATABASE_URL in .env (initial Neon setup).
migrate:
	./scripts/migrate.sh

# Build and (re)start the production stack on the Oracle VM.
deploy:
	docker compose -f compose.prod.yml up -d --build

test/up:
	docker compose up -d --wait

test/down:
	docker compose down -v

test: test/up
	TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test ./internal/repository/... -v
