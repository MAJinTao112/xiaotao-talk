package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	v1 "xiaotao-talk/api/v1"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/https_server"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/internal/service/chat"
	"xiaotao-talk/internal/service/kafka"
	"xiaotao-talk/pkg/zlog"
)

// main 是后端服务的入口,负责:
//  1. 加载配置(configs/config_local.toml)
//  2. 按配置启动 Kafka 或 Channel 消息链路
//  3. 以 HTTPS 启动 Gin HTTP 服务
//  4. 监听系统信号(Ctrl+C / kill),收到后优雅关闭
func main() {
	conf := config.GetConfig() // 读取 configs/config_local.toml
	host := conf.MainConfig.Host
	port := conf.MainConfig.Port
	kafkaConfig := conf.KafkaConfig
	if kafkaConfig.MessageMode != "kafka" && kafkaConfig.MessageMode != "channel" {
		zlog.Fatal("kafkaConfig.messageMode must be kafka or channel")
		return
	}
	key, err := config.JWTKey()
	if err != nil {
		zlog.Fatal(err.Error())
		return
	}
	v1.ConfigureAuth(key)
	if err := rpcclient.Init(conf.RPCConfig, key); err != nil {
		zlog.Fatal("初始化 RPC 客户端失败: " + err.Error())
		return
	}
	defer rpcclient.Close()
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()
	if kafkaConfig.MessageMode == "kafka" {
		if err := kafka.KafkaService.KafkaInit(); err != nil {
			zlog.Fatal("初始化 Kafka 失败: " + err.Error())
			return
		}
		go chat.KafkaChatServer.Start(runCtx)
	} else {
		go chat.ChatServer.Start()
	}
	recallDone := make(chan struct{})
	go func() {
		defer close(recallDone)
		chat.RunRecallOutbox(runCtx)
	}()

	// 以 HTTPS 启动 HTTP 服务(放后台协程,不阻塞主流程)。
	go func() {
		if err := https_server.GE.RunTLS(fmt.Sprintf("%s:%d", host, port), "certs/server.crt", "certs/server.key"); err != nil {
			zlog.Fatal("server running fault")
			return
		}
	}()

	// 设置信号监听:把系统信号(如 Ctrl+C=SIGINT、kill=SIGTERM)转送到 quit 通道
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 阻塞等待信号:程序会一直停在这里运行,直到用户按 Ctrl+C 或进程被 kill
	<-quit

	// 收到退出信号,按依赖顺序清理资源
	cancelRun()
	<-recallDone
	if kafkaConfig.MessageMode == "kafka" {
		kafka.KafkaService.KafkaClose()
	}

	zlog.Info("关闭服务器...")

	zlog.Info("服务器已关闭")

}
