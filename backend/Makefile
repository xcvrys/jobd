BIN := ./tmp/main

.PHONY: build run test test-e2e lint sqlc clean prepare

prepare:
	go mod download
	cd nodejs && npm install

build:
	go build -o $(BIN) ./cmd/jobd

run: build
	$(BIN)

test:
	go test ./...

test-e2e:
	go test ./e2e/...

lint:
	go vet ./...

sqlc:
	sqlc generate

clean:
	rm -f $(BIN)
