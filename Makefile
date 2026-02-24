MAIN_PATH=./cmd/api/main.go
BINARY_NAME=my-app

run:
	go run $(MAIN_PATH)

tidy:
	go fmt ./...
	go mod tidy