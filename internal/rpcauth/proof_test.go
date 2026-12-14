package rpcauth

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"xiaotao-talk/pkg/rpcapi"
)

type testUserServer struct {
	rpcapi.UnimplementedUserServiceServer
}

func (testUserServer) GetActiveActor(ctx context.Context, req *rpcapi.UserID) (*rpcapi.Actor, error) {
	return &rpcapi.Actor{UserId: Actor(ctx), Nickname: req.UserId}, nil
}

func TestSignedGRPC(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer(grpc.UnaryInterceptor(Server(key)))
	rpcapi.RegisterUserServiceServer(server, testUserServer{})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	dial := func(opts ...grpc.DialOption) rpcapi.UserServiceClient {
		t.Helper()
		conn, err := grpc.NewClient("passthrough:///bufconn",
			append([]grpc.DialOption{
				grpc.WithTransportCredentials(insecure.NewCredentials()),
				grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
					return listener.DialContext(ctx)
				}),
			}, opts...)...)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return rpcapi.NewUserServiceClient(conn)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req := &rpcapi.UserID{UserId: "target"}

	signed := dial(grpc.WithUnaryInterceptor(Client(key, time.Second)))
	got, err := signed.GetActiveActor(AsActor(ctx, "caller"), req)
	if err != nil || got.GetUserId() != "caller" || got.GetNickname() != "target" {
		t.Fatalf("signed call rejected or wrong actor: %v, %v", got, err)
	}
	attacks := map[string]rpcapi.UserServiceClient{
		"unsigned":  dial(),
		"wrong key": dial(grpc.WithUnaryInterceptor(Client(bytes.Repeat([]byte{8}, 32), time.Second))),
		"changed actor": dial(grpc.WithChainUnaryInterceptor(Client(key, time.Second),
			func(ctx context.Context, method string, req, res any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
				md, _ := metadata.FromOutgoingContext(ctx)
				md.Set(actorHeader, "different-caller")
				return invoke(metadata.NewOutgoingContext(ctx, md), method, req, res, cc, opts...)
			})),
		"changed payload": dial(grpc.WithChainUnaryInterceptor(Client(key, time.Second),
			func(ctx context.Context, method string, _, res any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
				return invoke(ctx, method, &rpcapi.UserID{UserId: "different-target"}, res, cc, opts...)
			})),
	}
	for name, client := range attacks {
		t.Run(name, func(t *testing.T) {
			_, err := client.GetActiveActor(AsActor(ctx, "caller"), req)
			if status.Code(err) != codes.Unauthenticated {
				t.Fatalf("want Unauthenticated, got %v", err)
			}
		})
	}
}
