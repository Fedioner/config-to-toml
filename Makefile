.PHONY: build run test generate

build: src/parser_generated.go
	@go build -o bin/config-to-toml ./cmd/config-to-toml

run: build
	@./bin/config-to-toml

test: src/parser_generated.go
	@go test ./...

generate:
	@go generate ./src

src/parser_generated.go: src/grammar.y src/parser.go
	@go generate ./src
