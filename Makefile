TEST_DATABASE_URL := postgres://foodbot:foodbot@localhost:5432/foodbot_test

.PHONY: test/up test/down test

test/up:
	docker compose up -d --wait

test/down:
	docker compose down -v

test: test/up
	TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test ./internal/repository/... -v
