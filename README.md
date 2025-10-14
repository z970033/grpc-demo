# Grpc-Demo

step1 透過prpto/demo.proto產生rpc/demo/
```
goctl rpc protoc proto/demo.proto --go_out=rpc/demo/pd --go-grpc_out=rpc/demo/pd --zrpc_out=rpc/demo -m
```
step2 啟動監聽grpc
```
go run rpc/demo/demo.go -f rpc/demo/etc/demo.yaml 
```