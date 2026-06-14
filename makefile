DC_FILE = docker-compose.yml
DC = docker compose

.PHONY: test-migrations
test-migrations:
	@echo "Проверяю файловую корректность миграций..."
	@env GOCACHE=/tmp/template-go-build-cache go test ./internal/infrastructure/database/migrations -run TestMigrationDirectories_AreValidForGoose
	@echo "Проверка миграций завершена"

.PHONY: test-migrations-integration
test-migrations-integration:
	@echo "Поднимаю PostgreSQL для integration-проверки миграций..."
	@$(DC) up -d db
	@echo "Запускаю integration-проверку миграций..."
	@env APP_MIGRATION_INTEGRATION=1 GOCACHE=/tmp/template-go-build-cache go test ./internal/infrastructure/database/migrations -run 'TestMigrationIntegration_' -count=1
	@echo "Integration-проверка миграций завершена"

.PHONY: lint-migrations
lint-migrations:
	@echo "Линтинг миграций против origin/dev..."
	@bash scripts/lint-migrations.sh origin/dev
	@echo "Линтинг миграций завершён"

.PHONY: check-migrations-local
check-migrations-local:
	@echo "Локальная проверка миграций: линтинг + файлы + fresh install + upgrade from baseline"
	@$(MAKE) lint-migrations
	@$(MAKE) test-migrations
	@$(MAKE) test-migrations-integration
	@echo "Локальная проверка миграций завершена"

.PHONY: reset-migrations
reset-migrations:
	@echo "Поднимаю PostgreSQL..."
	@$(DC) up -d db
	@echo "Пересоздаю базу данных..."
	@docker compose exec -T db psql -U template -d postgres -c "DROP DATABASE IF EXISTS template WITH (FORCE)"
	@docker compose exec -T db psql -U template -d postgres -c "CREATE DATABASE template"
	@echo "Применяю миграции..."
	@env GOCACHE=/tmp/template-go-build-cache go run ./cmd/initializer migrate up
	@echo "Сброс миграций завершён"

.PHONY: init
init:
	@echo "выполняется make mod ..."
	@rm -rf ./go.sum
	@echo "удаляю каталог vendor ..."
	@rm -rf ./vendor
	@echo "запускаю go mod tidy ..."
	@go mod tidy
	@echo "пересоздаю vendor ..."
	@go mod vendor
	@echo "настраиваю git hooks ..."
	@git config core.hooksPath .githooks
	@echo "Все команды успешно выполнены"

.PHONY: build-all
build-all:
	@go clean
	@echo "Выполняю сборку: bin/api из cmd/runtime"
	@go build -o bin/api cmd/runtime/main.go
	@echo "Выполняю сборку: bin/initializer из cmd/initializer"
	@go build -o bin/initializer cmd/initializer/main.go
	@echo "Выполняю сборку: bin/template из cmd/jobs/template"
	@go build -o bin/template cmd/jobs/template/main.go
	@echo "Все сборки успешно завершены"

.PHONY: swagger
swagger:
	@echo "выполняю init swag doc ..."
	@swag init -g main.go -d cmd/runtime,internal -o docs
	@echo "Swagger успешно собрал документацию"

.PHONY: run-db
run-db:
	@echo "Поднимаю только PostgreSQL..."
	@$(DC) up -d db
	@echo "PostgreSQL поднят"

.PHONY: run
run:
	@echo "Запускаю приложение на http://localhost:8080 ..."
	@env GOCACHE=/tmp/template-go-build-cache \
		APP_AUTH_ENABLED=true \
		APP_TRACING_ENABLED=false \
		APP_JAEGER_ENABLED=false \
		APP_AUTH_INITIALPASSWORD=1234 \
		APP_AUTH_COOKIE_NAME=refresh_token \
		APP_AUTH_COOKIE_PATH=/ \
		APP_AUTH_COOKIE_DOMAIN= \
		APP_AUTH_COOKIE_SECURE=false \
		APP_AUTH_COOKIE_HTTPONLY=true \
		APP_AUTH_COOKIE_SAMESITE=Lax \
		go run ./cmd/runtime

.PHONY: all
all:
	$(MAKE) init
	$(MAKE) build-all
	$(MAKE) swagger
	@echo "Все команды успешно выполнены"

docker_reset:
	@echo "Остановка всех контейнеров..."
	-@docker stop $$(docker ps -aq) 2>/dev/null || true
	@echo "Удаление всех контейнеров..."
	-@docker rm -f $$(docker ps -aq) 2>/dev/null || true
	@echo "Удаление всех volumes..."
	-@docker volume rm $$(docker volume ls -q) 2>/dev/null || true
	@echo "Полная очистка Docker..."
	@docker system prune -a --volumes -f
	@echo "Поднимаю docker-compose заново..."
	@docker-compose up -d
	@echo "Docker полностью очищен и перезапущен."

#С этим пока что не понятно что  делать:
.PHONY: generate-mocks
generate-mocks:
	@echo "Generating mocks..."
	@go generate ./internal/store/...

.PHONY: docs
docs:
	@echo "Запускаю MkDocs на http://127.0.0.1:8765 ..."
	@mkdocs serve --dev-addr=127.0.0.1:8765 --open

# Расшифровать (из репозитория в промежуточный .env.decoder, не перезаписывая .env)
.PHONY: decode
decode:
	@echo "Decoding environment..."
	@gpg --quiet --decrypt --batch --yes environment.txt.gpg > .env.decoder
	@echo "Done: .env.decoder created"

# Зашифровать (из локального .env в файл для коммита)
.PHONY: encode
encode:
	@echo "Encoding environment..."
	@bash -c 'read -s -p "GPG Passphrase: " PASSPHRASE; echo ""; printf "%s" "$$PASSPHRASE" | gpg --quiet --symmetric --cipher-algo AES256 --batch --yes --pinentry-mode loopback --passphrase-fd 0 --output environment.txt.gpg .env'
	@echo "Done: environment.txt.gpg updated."
