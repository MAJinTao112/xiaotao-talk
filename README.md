# xiaotao talk

使用 Go 和 Vue 3 的即时通讯项目，支持好友、群组、实时聊天、文件消息和一对一音视频通话。

## GoLand 本地开发

在项目根目录运行 `docker compose -f deploy/docker-compose.dev.yml up -d --wait`。这个配置只启动 MySQL、Redis、etcd 和 Kafka，不构建前后端镜像。

在 GoLand 中将工作目录设为项目根目录，先运行 [RPC 服务](cmd/rpc_service/main.go)，再运行 [Gin 网关](cmd/gateway/main.go)。它们读取 `configs/config_local.toml`，通过 `127.0.0.1` 连接开发容器。

## 整套 Docker 预览（另一种运行方式）

启动 Docker Desktop，准备好项目根目录中的 `certs/server.crt` 和 `certs/server.key`（容器内的 HTTPS 网关需要它们），然后运行：

```sh
docker compose -f deploy/docker-compose.preview.yml up -d --build --wait
```

打开 [本地登录页](http://127.0.0.1:8081/login)。预览仅监听本机，有独立的数据库和文件卷；修改 `web/chat-server/src` 后会热更新。用 `docker compose -f deploy/docker-compose.preview.yml stop` 暂停预览，数据会保留。

## 后端怎么工作

- **业务请求**：浏览器通过 HTTPS 请求 Gin；登录、好友、群组、会话和历史消息查询由 Gin 调用自研 [T-RPC-Go](https://github.com/MAJinTao112/T-RPC-Go) 业务服务。五个服务目前运行在同一个 RPC 进程，使用 etcd 注册与发现。
- **实时消息**：网页通过 WebSocket 发消息。网关将消息写入 Kafka（默认）或进程内 Channel，再由共用的处理器写入 MySQL、更新已有 Redis 缓存，并推送给在线用户。Kafka 使用会话 ID 作为分区键。
- **音视频通话**：WebSocket 转发 WebRTC 信令。音视频媒体由浏览器直连，必要时经配置好的 Coturn 中转，不经过聊天消息队列。

本地启动、配置和验证见 [RPC 与 Kafka 集成说明](docs/RPC_INTEGRATION.md)。压力测试的启动方式和指标见 [分层压测说明](test/load/README.md)。

## 主要目录

- [cmd/gateway](cmd/gateway)：HTTPS 与 WebSocket 网关入口。
- [cmd/rpc_service](cmd/rpc_service)：业务 RPC 服务入口。
- [internal/service/chat](internal/service/chat)：实时消息链路与在线连接管理。
- [web/chat-server](web/chat-server)：Vue 前端。

## 来源与许可

本项目基于上游 [KamaChat](https://github.com/youngyangyang04/KamaChat) 二次开发，沿用 [GPL-3.0 许可](LICENSE)。
