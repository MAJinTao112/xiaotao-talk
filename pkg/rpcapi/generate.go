package rpcapi

//go:generate protoc -I ../.. --go_out=../.. --go_opt=module=xiaotao-talk --go-grpc_out=../.. --go-grpc_opt=module=xiaotao-talk ../../proto/user.proto ../../proto/chat.proto ../../proto/moment.proto
