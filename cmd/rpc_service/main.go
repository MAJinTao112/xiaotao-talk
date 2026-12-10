package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	trpc "github.com/MAJinTao112/T-RPC-Go"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/rpcservice"
	"xiaotao-talk/pkg/rpcapi"
)

func main() {
	conf := config.GetConfig().RPCConfig
	key, err := config.JWTKey()
	if err != nil {
		log.Fatal(err)
	}
	if len(conf.EtcdEndpoints) == 0 {
		conf.EtcdEndpoints = []string{"127.0.0.1:2379"}
	}
	if conf.ListenAddr == "" {
		conf.ListenAddr = "127.0.0.1:9100"
	}
	if conf.AdvertiseAddr == "" {
		conf.AdvertiseAddr = "127.0.0.1:9100"
	}
	if conf.RegistryTTL <= 0 {
		conf.RegistryTTL = 10
	}

	registry, err := trpc.NewRegistry(conf.EtcdEndpoints)
	if err != nil {
		log.Fatal(err)
	}
	defer registry.Close()

	server, err := trpc.NewServer(conf.ListenAddr)
	if err != nil {
		log.Fatal(err)
	}
	handlers := map[string]func(*rpcapi.Request, *rpcapi.Reply) error{
		rpcapi.UserService:    (&rpcservice.UserService{}).Call,
		rpcapi.ContactService: (&rpcservice.ContactService{}).Call,
		rpcapi.GroupService:   (&rpcservice.GroupService{}).Call,
		rpcapi.SessionService: (&rpcservice.SessionService{}).Call,
		rpcapi.MessageService: (&rpcservice.MessageService{}).Call,
		rpcapi.MomentService:  (&rpcservice.MomentService{}).Call,
	}
	for _, name := range rpcapi.ServiceNames {
		server.Register(name, &rpcservice.Guard{Service: name, Key: key, Handle: handlers[name]})
	}

	for _, serviceName := range rpcapi.ServiceNames {
		if err := registry.Register(serviceName, trpc.Instance{
			Addr: conf.AdvertiseAddr,
		}, conf.RegistryTTL); err != nil {
			log.Fatal(err)
		}
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("RPC services %v listening on %s", rpcapi.ServiceNames, conf.ListenAddr)
		errCh <- server.Start()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-sigCh:
		log.Printf("received %s, shutting down RPC services", sig)
	case err := <-errCh:
		if err != nil {
			log.Printf("RPC services stopped: %v", err)
		}
	}
	server.Shutdown()
}
