.PHONY: clean

all: generate-grpc

generate-grpc:
	go generate protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=.  --go-grpc_opt=paths=source_relative --verbose api/api.proto

clean:
	rm api/api.db.go
	rm api/api_grpc.pb.go
