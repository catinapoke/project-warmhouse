LOCAL_BIN := $(CURDIR)/.bin
PROTO_DEPS_DIR := $(CURDIR)/.proto-deps
GOMODCACHE := $(shell go env GOMODCACHE)
GRPC_GATEWAY_DIR := $(firstword $(wildcard $(GOMODCACHE)/github.com/grpc-ecosystem/grpc-gateway/v2@*))
SERVICE_PROTOS := auth.proto device_hub.proto hub_connector.proto telemetry.proto
SERVICE_SWAGGERS := auth.swagger.json device_hub.swagger.json hub_connector.swagger.json telemetry.swagger.json

.PHONY: install-tools generate

install-tools:
	mkdir -p "$(LOCAL_BIN)"
	GOBIN="$(LOCAL_BIN)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	test -n "$(GRPC_GATEWAY_DIR)"
	chmod -R u+w "$(PROTO_DEPS_DIR)" 2>/dev/null || true
	rm -rf "$(PROTO_DEPS_DIR)"
	mkdir -p "$(PROTO_DEPS_DIR)/protoc-gen-openapiv2"
	cp -R "$(GRPC_GATEWAY_DIR)/protoc-gen-openapiv2/options" "$(PROTO_DEPS_DIR)/protoc-gen-openapiv2/"
	mkdir -p "$(PROTO_DEPS_DIR)/google/api"
	curl -fsSL "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto" -o "$(PROTO_DEPS_DIR)/google/api/annotations.proto"
	curl -fsSL "https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto" -o "$(PROTO_DEPS_DIR)/google/api/http.proto"

generate: $(SERVICE_SWAGGERS) api.swagger.json

%.swagger.json: %.proto common.proto
	PATH="$(LOCAL_BIN):$$PATH" protoc \
		-I. \
		-I"$(PROTO_DEPS_DIR)" \
		--openapiv2_out=. \
		--openapiv2_opt=allow_merge=true \
		--openapiv2_opt=merge_file_name=$* \
		$<

api.swagger.json: sync.proto
	PATH="$(LOCAL_BIN):$$PATH" protoc \
		-I. \
		-I"$(PROTO_DEPS_DIR)" \
		--openapiv2_out=. \
		--openapiv2_opt=allow_merge=true \
		--openapiv2_opt=merge_file_name=api \
		$<