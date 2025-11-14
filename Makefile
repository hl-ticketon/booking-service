generate-doc:
	@echo "Generating documentation..."
	swag init --generalInfo cmd/api/main.go

migration-create:
	@echo "Creating new migration..."
	migrate create -ext sql -dir migrations -format 20060102150405 $(filter-out $@,$(MAKECMDGOALS))

migrate-up:
	@echo "Running migrations up..."
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	@echo "Running migrations down..."
	migrate -path migrations -database "$(DB_URL)" down

migrate-force:
	@echo "Force migration version..."
	migrate -path migrations -database "$(DB_URL)" force $(filter-out $@,$(MAKECMDGOALS))

migrate-version:
	@echo "Current migration version..."
	migrate -path migrations -database "$(DB_URL)" version

test:
	@go test $(filter-out $@,$(MAKECMDGOALS))

test_coverage:
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out


# placeholder for make args
# $(filter-out $@,$(MAKECMDGOALS))
# для того что бы мейк мог принимать аргументы
%:
	@: