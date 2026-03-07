LOCAL_BIN := $(CURDIR)/.bin
PROTO_INCLUDE_DIR := $(LOCAL_BIN)/include
GRPC_GATEWAY_VERSION := v2.28.0
# auth_service/auth.proto device_hub/hub.proto hub_connector/connector.proto telemetry_service/telemetry.proto
PROTO_FILES := ./auth_service/auth.proto \
	./device_hub/hub.proto \
	./hub_connector/connector.proto \
	./telemetry_service/telemetry.proto

.PHONY: install-tools generate

install-tools:
	mkdir -p "$(LOCAL_BIN)"
	GOBIN="$(LOCAL_BIN)" go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN="$(LOCAL_BIN)" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	GOBIN="$(LOCAL_BIN)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@$(GRPC_GATEWAY_VERSION)
	GOBIN="$(LOCAL_BIN)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@$(GRPC_GATEWAY_VERSION)
	mkdir -p "$(PROTO_INCLUDE_DIR)/protoc-gen-openapiv2/options" "$(PROTO_INCLUDE_DIR)/google/api"
	curl -fsSL "https://raw.githubusercontent.com/grpc-ecosystem/grpc-gateway/$(GRPC_GATEWAY_VERSION)/protoc-gen-openapiv2/options/annotations.proto" -o "$(PROTO_INCLUDE_DIR)/protoc-gen-openapiv2/options/annotations.proto"
	curl -fsSL "https://raw.githubusercontent.com/grpc-ecosystem/grpc-gateway/$(GRPC_GATEWAY_VERSION)/protoc-gen-openapiv2/options/openapiv2.proto" -o "$(PROTO_INCLUDE_DIR)/protoc-gen-openapiv2/options/openapiv2.proto"
	curl -fsSL "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto" -o "$(PROTO_INCLUDE_DIR)/google/api/annotations.proto"
	curl -fsSL "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto" -o "$(PROTO_INCLUDE_DIR)/google/api/http.proto"

generate:
	@for file in $(PROTO_FILES); do \
		PATH="$(LOCAL_BIN):$$PATH" protoc \
			-I. \
			-I"$(PROTO_INCLUDE_DIR)" \
			--go_out=. \
			--go-grpc_out=. \
			--grpc-gateway_out=. \
			--openapiv2_out=. \
			--openapiv2_opt=allow_merge=true \
			--openapiv2_opt=merge_file_name=api \
			$$file || exit $$?; \
	done

up:
	docker compose up