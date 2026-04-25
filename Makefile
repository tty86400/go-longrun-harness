.PHONY: build test demo-mock

build:
	go build ./cmd/harness

test:
	go test ./...

demo-mock:
	go run ./cmd/harness -config examples/config.mock.json -task examples/tasks/mock_hello.md
