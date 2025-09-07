DB_URL=postgres://chatapp:123456@localhost:5433/chatdb?sslmode=disable

.PHONY: migrate-up migrate-down migrate-reset migrate-status migrate-create

migrate-up:
	@if [ -z "$(dir)" ]; then \
		echo "Usage: make migrate-up dir=internal/db/auth/migrations"; \
	else \
		goose -dir $(dir) postgres "$(DB_URL)" up; \
	fi

migrate-down:
	@if [ -z "$(dir)" ]; then \
		echo "Usage: make migrate-down dir=internal/db/auth/migrations"; \
	else \
		goose -dir $(dir) postgres "$(DB_URL)" down; \
	fi

migrate-reset:
	@if [ -z "$(dir)" ]; then \
		echo "Usage: make migrate-reset dir=internal/db/auth/migrations"; \
	else \
		goose -dir $(dir) postgres "$(DB_URL)" reset; \
	fi

migrate-status:
	@if [ -z "$(dir)" ]; then \
		echo "Usage: make migrate-status dir=internal/db/auth/migrations"; \
	else \
		goose -dir $(dir) postgres "$(DB_URL)" status; \
	fi

migrate-create:
	@if [ -z "$(dir)" ] || [ -z "$(name)" ]; then \
		echo "Usage: make migrate-create dir=internal/db/auth/migrations name=add_users_table"; \
	else \
		goose -dir $(dir) create $(name) sql; \
	fi
