package serviceapp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
	"go.etcd.io/etcd/client/v3/naming/endpoints"
	"google.golang.org/grpc"
	v1 "xiaotao-talk/api/v1"
	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/rpcauth"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/internal/rpcservice"
	"xiaotao-talk/internal/service/chat"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/internal/service/kafka"
	myredis "xiaotao-talk/internal/service/redis"
	"xiaotao-talk/pkg/rpcapi"
)

func Run(role string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	conf := config.GetConfig()
	key, err := config.JWTKey()
	if err != nil {
		return err
	}
	ep := conf.RPCConfig.Endpoint(role)
	listener, err := net.Listen("tcp", ep.ListenAddr)
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpc.NewServer(grpc.UnaryInterceptor(rpcauth.Server(key)))
	var httpServer *http.Server
	var httpListener net.Listener
	if ep.HTTPListen != "" {
		httpListener, err = net.Listen("tcp", ep.HTTPListen)
		if err != nil {
			return err
		}
		defer httpListener.Close()
	}

	var lookup rpcservice.ActorLookup
	switch role {
	case "user":
		rpcapi.RegisterUserServiceServer(server, &rpcservice.UserService{
			Sessions: auth.NewManager(key, myredis.Sessions{}, auth.SessionTTL),
		})
	case "chat":
		rpcapi.RegisterContactServiceServer(server, &rpcservice.ContactService{})
		rpcapi.RegisterGroupServiceServer(server, &rpcservice.GroupService{})
		rpcapi.RegisterSessionServiceServer(server, &rpcservice.SessionService{})
		rpcapi.RegisterMessageServiceServer(server, &rpcservice.MessageService{})
		rpcapi.RegisterChatControlServiceServer(server, &rpcservice.ChatControlService{})
	case "moment":
		client, err := rpcclient.NewDirectory(conf.RPCConfig, key)
		if err != nil {
			return err
		}
		defer client.Close()
		directory := rpcservice.MomentDirectory{Client: client}
		lookup = directory.ActiveUser
		gormservice.ConfigureMomentDirectory(directory)
		rpcapi.RegisterMomentServiceServer(server, &rpcservice.MomentService{Directory: directory})
	}
	if httpListener != nil {
		httpServer = &http.Server{
			Handler:           httpRoutes(role, v1.ConfigureAuth(key), lookup),
			ReadHeaderTimeout: 5 * time.Second,
		}
	}

	registry, err := clientv3.New(clientv3.Config{
		Endpoints: conf.RPCConfig.RegistryEndpoints(), DialTimeout: 5 * time.Second,
		DialOptions: []grpc.DialOption{grpc.WithNoProxy()},
	})
	if err != nil {
		return err
	}
	defer registry.Close()
	ttl := conf.RPCConfig.RegistryTTL
	if ttl <= 0 {
		ttl = 10
	}
	// Bound initial registration without tying the renewable lease to a
	// short-lived startup context.
	startup, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	lease, err := registry.Grant(startup, ttl)
	if err != nil {
		return fmt.Errorf("grant registry lease: %w", err)
	}
	session, err := concurrency.NewSession(registry, concurrency.WithLease(lease.ID))
	if err != nil {
		return err
	}
	defer session.Close()
	target := conf.RPCConfig.RegistryTarget(role)
	manager, err := endpoints.NewManager(registry, target)
	if err != nil {
		return err
	}
	if err := manager.AddEndpoint(startup, strings.Join([]string{target, ep.AdvertiseAddr}, "/"),
		endpoints.Endpoint{Addr: ep.AdvertiseAddr}, clientv3.WithLease(session.Lease())); err != nil {
		return fmt.Errorf("register %s: %w", role, err)
	}

	if role == "chat" {
		shutdownChat, err := startChat(ctx, conf.KafkaConfig.MessageMode)
		if err != nil {
			return err
		}
		defer shutdownChat()
	}

	errCh := make(chan error, 2)
	go func() { errCh <- server.Serve(listener) }()
	if httpServer != nil {
		go func() { errCh <- httpServer.Serve(httpListener) }()
	}
	log.Printf("%s ready: gRPC=%s (etcd: %s), HTTP=%s", role, ep.ListenAddr, target, ep.HTTPListen)

	select {
	case <-ctx.Done():
	case <-session.Done():
		err = errors.New("etcd service lease expired")
	case err = <-errCh:
	}
	stop()
	timer := time.AfterFunc(5*time.Second, server.Stop)
	server.GracefulStop()
	timer.Stop()
	if httpServer != nil {
		drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(drain)
	}
	return err
}

func startChat(parent context.Context, mode string) (func(), error) {
	ctx, cancel := context.WithCancel(parent)
	var workers sync.WaitGroup
	switch mode {
	case "kafka":
		if err := kafka.KafkaService.KafkaInit(); err != nil {
			cancel()
			return nil, err
		}
		workers.Go(func() { chat.KafkaChatServer.Start(ctx) })
	case "channel":
		workers.Go(func() { chat.ChatServer.Start(ctx) })
	default:
		cancel()
		return nil, errors.New("kafkaConfig.messageMode must be kafka or channel")
	}
	workers.Go(func() { chat.RunRecallOutbox(ctx) })
	return func() {
		cancel()
		workers.Wait()
		if mode == "kafka" {
			kafka.KafkaService.KafkaClose()
		}
	}, nil
}
