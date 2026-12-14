package rpcclient

import (
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/naming/resolver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/rpcauth"
	"xiaotao-talk/pkg/rpcapi"
)

// Directory is the shared pair of connections for User and Chat.
type Directory struct {
	registry   *clientv3.Client
	user, chat *grpc.ClientConn
}

type Client struct {
	*Directory
	moment *grpc.ClientConn
}

func New(conf config.RPCConfig, key []byte) (*Client, error) {
	d, moment, err := dial(conf, key, true)
	if err != nil {
		return nil, err
	}
	return &Client{Directory: d, moment: moment}, nil
}

func NewDirectory(conf config.RPCConfig, key []byte) (*Directory, error) {
	d, _, err := dial(conf, key, false)
	return d, err
}

func dial(conf config.RPCConfig, key []byte, includeMoment bool) (*Directory, *grpc.ClientConn, error) {
	timeout := time.Duration(conf.ClientTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	registry, err := clientv3.New(clientv3.Config{
		Endpoints: conf.RegistryEndpoints(), DialTimeout: timeout,
		DialOptions: []grpc.DialOption{grpc.WithNoProxy()},
	})
	if err != nil {
		return nil, nil, err
	}
	d := &Directory{registry: registry}
	builder, err := resolver.NewBuilder(registry)
	if err != nil {
		d.Close()
		return nil, nil, err
	}
	open := func(role string) (*grpc.ClientConn, error) {
		return grpc.NewClient("etcd:///"+conf.RegistryTarget(role),
			grpc.WithResolvers(builder), grpc.WithTransportCredentials(insecure.NewCredentials()),
			// The logical resolver target is not a hostname in NO_PROXY.
			grpc.WithNoProxy(), grpc.WithUnaryInterceptor(rpcauth.Client(key, timeout)))
	}
	d.user, err = open("user")
	if err != nil {
		d.Close()
		return nil, nil, err
	}
	d.chat, err = open("chat")
	if err != nil {
		d.Close()
		return nil, nil, err
	}
	if !includeMoment {
		return d, nil, nil
	}
	moment, err := open("moment")
	if err != nil {
		d.Close()
		return nil, nil, err
	}
	return d, moment, nil
}

func (d *Directory) Close() {
	for _, conn := range []*grpc.ClientConn{d.user, d.chat} {
		if conn != nil {
			_ = conn.Close()
		}
	}
	_ = d.registry.Close()
}

func (c *Client) Close() {
	_ = c.moment.Close()
	c.Directory.Close()
}

func (d *Directory) User() rpcapi.UserServiceClient { return rpcapi.NewUserServiceClient(d.user) }
func (d *Directory) Contact() rpcapi.ContactServiceClient {
	return rpcapi.NewContactServiceClient(d.chat)
}
func (d *Directory) Group() rpcapi.GroupServiceClient { return rpcapi.NewGroupServiceClient(d.chat) }
func (d *Directory) Session() rpcapi.SessionServiceClient {
	return rpcapi.NewSessionServiceClient(d.chat)
}
func (d *Directory) Message() rpcapi.MessageServiceClient {
	return rpcapi.NewMessageServiceClient(d.chat)
}
func (d *Directory) ChatControl() rpcapi.ChatControlServiceClient {
	return rpcapi.NewChatControlServiceClient(d.chat)
}
func (c *Client) Moment() rpcapi.MomentServiceClient { return rpcapi.NewMomentServiceClient(c.moment) }
