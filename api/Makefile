# Generate Go code from proto files

# Install required tools if not present:
# go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
# go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

PROTO_DIR := api/proto
OUT_DIR := api

.PHONY: proto
proto:
	@echo "Generating Go code from proto files..."
	protoc --go_out=$(OUT_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(OUT_DIR) --go-grpc_opt=paths=source_relative \
		-I=$(PROTO_DIR) \
		$(PROTO_DIR)/v1/*.proto
	@echo "Proto generation complete!"

.PHONY: proto-clean
proto-clean:
	@echo "Cleaning generated proto files..."
	find $(OUT_DIR) -name "*.pb.go" -type f -delete
	@echo "Clean complete!"
