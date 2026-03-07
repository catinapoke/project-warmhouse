LOCAL_BIN := $(CURDIR)/.bin
PROTO_DEPS_DIR := $(CURDIR)/.proto-deps
GOMODCACHE := $(shell go env GOMODCACHE)
GRPC_GATEWAY_DIR := $(firstword $(wildcard $(GOMODCACHE)/github.com/grpc-ecosystem/grpc-gateway/v2@*))
PROTO_FILES := $(wildcard *.proto)

.PHONY: install-tools generate

install-tools:
	mkdir -p "$(LOCAL_BIN)"
	GOBIN="$(LOCAL_BIN)" go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN="$(LOCAL_BIN)" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	GOBIN="$(LOCAL_BIN)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	test -n "$(GRPC_GATEWAY_DIR)"
	rm -rf "$(PROTO_DEPS_DIR)"
	mkdir -p "$(PROTO_DEPS_DIR)/protoc-gen-openapiv2"
	cp -R "$(GRPC_GATEWAY_DIR)/protoc-gen-openapiv2/options" "$(PROTO_DEPS_DIR)/protoc-gen-openapiv2/"
	mkdir -p "$(PROTO_DEPS_DIR)/google/api"
	curl -fsSL "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto" -o "$(PROTO_DEPS_DIR)/google/api/annotations.proto"
	curl -fsSL "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto" -o "$(PROTO_DEPS_DIR)/google/api/http.proto"

generate:
	PATH="$(LOCAL_BIN):$$PATH" protoc \
		-I. \
		-I"$(PROTO_DEPS_DIR)" \
		--go_out=. \
		--go-grpc_out=. \
		--openapiv2_out=. \
		--openapiv2_opt=allow_merge=true \
		--openapiv2_opt=merge_file_name=api \
		$(PROTO_FILES)