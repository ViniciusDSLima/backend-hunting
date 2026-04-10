.PHONY: swagger
swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.8.12 init -g main.go -o docs -d cmd/api,internal/infrastructure/http,internal/infrastructure/http/dto/input,internal/infrastructure/swagger
