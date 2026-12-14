package rpcauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

const actorHeader = "xiaotao-actor"
const timeHeader = "xiaotao-signed-at"
const proofHeader = "xiaotao-proof"

type actorKey struct{}

func AsActor(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, actorKey{}, userID)
}

func Actor(ctx context.Context) string {
	userID, _ := ctx.Value(actorKey{}).(string)
	return userID
}

func proof(key []byte, method, actor, signedAt string, payload any) ([]byte, error) {
	msg, ok := payload.(proto.Message)
	if !ok {
		return nil, status.Error(codes.Internal, "expected protobuf request")
	}
	wire, err := (proto.MarshalOptions{Deterministic: true}).Marshal(msg)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "cannot encode protobuf request")
	}
	mac := hmac.New(sha256.New, key)
	data, _ := json.Marshal([]any{"xiaotao-grpc-v1", method, actor, signedAt, wire})
	mac.Write(data)
	return mac.Sum(nil), nil
}

func Client(key []byte, timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		signedAt, actor := strconv.FormatInt(time.Now().Unix(), 10), Actor(ctx)
		mac, err := proof(key, method, actor, signedAt, req)
		if err != nil {
			return err
		}
		md, _ := metadata.FromOutgoingContext(ctx)
		if md == nil {
			md = metadata.MD{}
		}
		md.Set(actorHeader, actor)
		md.Set(timeHeader, signedAt)
		md.Set(proofHeader, hex.EncodeToString(mac))
		return invoke(metadata.NewOutgoingContext(ctx, md), method, req, reply, cc, opts...)
	}
}

func Server(key []byte) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		actors := metadata.ValueFromIncomingContext(ctx, actorHeader)
		times := metadata.ValueFromIncomingContext(ctx, timeHeader)
		proofs := metadata.ValueFromIncomingContext(ctx, proofHeader)
		denied := status.Error(codes.Unauthenticated, "invalid internal RPC proof")
		if len(key) < 32 || len(actors) != 1 || len(times) != 1 || len(proofs) != 1 {
			return nil, denied
		}
		signedAt, err := strconv.ParseInt(times[0], 10, 64)
		now := time.Now().Unix()
		if err != nil || signedAt < now-60 || signedAt > now+15 {
			return nil, denied
		}
		got, err := hex.DecodeString(proofs[0])
		if err != nil {
			return nil, denied
		}
		want, err := proof(key, info.FullMethod, actors[0], times[0], req)
		if err != nil || !hmac.Equal(got, want) {
			return nil, denied
		}
		return handler(AsActor(ctx, actors[0]), req)
	}
}
