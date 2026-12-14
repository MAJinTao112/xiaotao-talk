package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	v1 "xiaotao-talk/api/v1"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/https_server"
	"xiaotao-talk/internal/rpcclient"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	conf := config.GetConfig()
	key, err := config.JWTKey()
	if err != nil {
		return err
	}
	client, err := rpcclient.New(conf.RPCConfig, key)
	if err != nil {
		return err
	}
	defer client.Close()
	v1.ConfigureRPC(client)
	v1.ConfigureAuth(key)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", conf.MainConfig.Host, conf.MainConfig.Port),
		Handler:           https_server.GE,
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- server.ListenAndServeTLS("certs/server.crt", "certs/server.key") }()
	select {
	case err = <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(drain)
	}
	return nil
}
