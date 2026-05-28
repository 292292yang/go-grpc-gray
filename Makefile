PROTOC ?= protoc
PROTO_DIR := proto
GO_OUT := gen

.PHONY: proto tidy test

proto:
	$(PROTOC) \
		-I $(PROTO_DIR) \
		--go_out=$(GO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(GO_OUT) --go-grpc_opt=paths=source_relative \
		proto/user/v1/user.proto

build:
	go build -o bin/server-v1 ./cmd/server-v1
	go build -o bin/server-v2 ./cmd/server-v2
	go build -o bin/client ./cmd/client

run-v1:
	go run ./cmd/server-v1

run-v2:
	go run ./cmd/server-v2

run-client:
	go run ./cmd/client

clean:
	rm -rf bin
