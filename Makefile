gen-proto:
	protoc -I proto \
	--go_out=./ --go_opt=module=github.com/valenrio66/try-grpc \
	--go-grpc_out=./ --go-grpc_opt=module=github.com/valenrio66/try-grpc \
	--validate_out="lang=go,module=github.com/valenrio66/try-grpc:." \
	proto/*.proto

run:
	go run cmd/api/main.go

migrate-create:
	dbmate new $(name)

migrate-up:
	dbmate up

migrate-down:
	dbmate down