protoPath=./proto

api:
	cd api && go run .

user:
	cd app/user && go run .

proto:
	protoc --go_out=. -I${protoPath} types.proto
	protoc --go_out=. --go-grpc_out=. -I${protoPath} user.proto

gen-api:
	goctl api go --api api/desc/api.api --home ./api/template --dir ./api --style go_zero
	goctl api swagger --api api/desc/api.api --dir docs

gen-user-rpc:
	goctl rpc protoc ./app/user/user.proto --style=go_zero --go_out=./app/user/types --go-grpc_out=./app/user/types --zrpc_out=./app/user --style=go_zero --home ./app/template

gen-user-rpc2:
	go run tools/go-zero-rpc/main.go --proto ./proto/user.proto --go_out=app/user --grpc_out=app/user --zrpc_out=./app/user --style=go_zero

build-api-linux:
	rm -rf ./bin/api
	GO111MODULE=on GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/api api/core.go

build-user-linux:
	rm -rf ./bin/user
	GO111MODULE=on GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/user app/user/user.go