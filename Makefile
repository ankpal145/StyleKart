.PHONY: build test vet run-server run-reconciler run-reconciler-json clean

build:
	go build ./...

test:
	go test ./... -v -count=1

cover:
	go test ./... -cover -count=1

vet:
	go vet ./...

run-server:
	go run ./cmd/ server

run-reconciler:
	go run ./cmd/ reconciler

run-reconciler-json:
	go run ./cmd/ reconciler -json

clean:
	go clean ./...
