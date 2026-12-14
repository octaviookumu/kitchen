run-order:
	@go run services/order/*.go

run-kitchen:
	@go run services/kitchen/*.go

gen:
	@protoc \
		--proto_path=protobuf protobuf/order.proto \
		--go_out=services/common/genproto/order --go_opt=paths=source_relative \
		--go-grpc_out=services/common/genproto/order \
		--go-grpc_opt=paths=source_relative