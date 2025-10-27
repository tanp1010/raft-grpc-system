# Makefile for raft-grpc-system

.PHONY: build test run proto lint clean

build:
	go build -o bin/node ./cmd/node
	go build -o bin/coordinator ./cmd/coordinator

test:
	go test -v ./...

run:
	go run ./cmd/coordinator

proto:
	protoc --go_out=. --go-grpc_out=. api/raftpb/raft.proto

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/
