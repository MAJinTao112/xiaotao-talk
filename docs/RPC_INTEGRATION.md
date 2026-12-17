# gRPC 服务拆分

一个仓库、四个独立 Go 进程，浏览器接口不变：

| 程序 | 本机默认端口 | 职责 |
| --- | --- | --- |
| `cmd/gateway` | HTTPS 8000 | 浏览器入口、Cookie 校验、限流、业务请求转发 |
| `cmd/user` | gRPC 9101 | 账号、资料、登录 JWT 签发与撤销 |
| `cmd/chat` | gRPC 9102、HTTP 8001 | 好友、群组、会话、消息、图片、WebSocket、消息处理和撤回补偿 |
| `cmd/moment` | gRPC 9103、HTTP 8002 | 动态、评论、点赞和受保护媒体 |

网关通过 etcd 发现三组 gRPC 地址。浏览器仍然连接原来的 HTTPS API 和 `/wss`；网关把 WebSocket 和媒体请求代理到对应服务。WebSocket 连接和消费者同在 Chat 进程，不依赖跨节点广播。

动态服务通过 Chat gRPC 获取好友可见范围，并通过 User gRPC 批量取昵称、头像。普通业务权限在业务服务端校验，接收方只信任由网关签名的登录身份，不信任浏览器提交的操作者 ID。

## 本地运行

在根目录启动依赖容器，再用四个终端或 GoLand 分别启动。首次启动准备配置、JWT 密钥及本地 HTTPS 证书，参见 [README](../README.md)。

```sh
docker compose -f deploy/docker-compose.dev.yml up -d --wait
go run ./cmd/user
go run ./cmd/chat
go run ./cmd/moment
go run ./cmd/gateway
```

`configs/config_local.toml` 旧版 `[rpcConfig]` 的 `listenAddr`、`advertiseAddr` 和 `enabled` 不再使用。本机可沿用原来的数据库、Redis、Kafka 配置；未设置的服务地址使用上表默认值。使用 `docker compose -f deploy/docker-compose.dev.yml exec -T etcd etcdctl get xiaotao-talk/grpc/v1/ --prefix` 可检查三组注册地址。

| 配置 | 用途 |
| --- | --- |
| `rpcConfig.etcdEndpoints` | 服务发现地址 |
| `rpcConfig.namespace` | 注册键前缀，默认 `xiaotao-talk/grpc/v1` |
| `rpcConfig.{user,chat,moment}.listenAddr` | 进程绑定的本地 gRPC 地址 |
| `rpcConfig.{user,chat,moment}.advertiseAddr` | 注册给其他服务访问的地址，容器中用服务名 |
| `rpcConfig.{chat,moment}.httpListen/httpURL` | 内部 HTTP 绑定地址及网关代理目标 |
| `rpcConfig.registryTTL/clientTimeoutSeconds` | etcd 租约（默认 10 秒）/ RPC 超时（默认 3 秒） |
| `kafkaConfig.messageMode` | `kafka` 或 `channel`，切换后重启 Chat |

## gRPC 契约和安全边界

三个 Protobuf 文件对应 User、Chat、Moment 三个业务进程：

- [user.proto](../proto/user.proto)：`UserService`，以及供其他契约导入的 `Empty`、`Reply` 和用户 ID 类型。
- [chat.proto](../proto/chat.proto)：`ContactService`、`GroupService`、`SessionService`、`MessageService` 及内部的 `ChatControlService`。
- [moment.proto](../proto/moment.proto)：`MomentService`。

文件分开后仍使用同一个 `xiaotao.v1` Protobuf 包与 Go 的 `rpcapi` 包；现有 RPC 路径和消息字段编号不变。网关把浏览器的 JSON 请求直接绑定到生成的 Protobuf 请求结构，再调用对应的 gRPC 方法。`Reply.data_json` 仍沿用旧 HTTP 响应数据形状，让 Vue 前端保持兼容。修改契约后使用 `protoc`、`protoc-gen-go` 和 `protoc-gen-go-grpc` 运行 `go generate ./pkg/rpcapi`，提交生成的 Go 文件。

内部 unary RPC 通过拦截器校验覆盖方法、操作者、时间和请求体的 HMAC；签名不是加密，也不是完整防重放。默认只绑定回环地址；Docker 预览仅在项目内部网络监听，不发布业务服务端口。当前不要跨不受信的网络直连；跨主机部署前需补齐传输层 TLS/mTLS（包括内部 HTTP 代理链路）及网络隔离。浏览器到网关仍是 HTTPS/WSS。

## 消息与存储边界

- Kafka 和 Channel 是同一处理器的两种入口。Kafka 才有持久队列和消费位点；以规范化会话键做分区键，持久化/处理成功后提交。临时故障退避重试，永久错误先写死信 Topic。
- WebRTC 的信令通过 WebSocket 转发，媒体由浏览器直连或走 Coturn；本轮不修改前端媒体传输逻辑。
- 目前共享一个 MySQL schema、Redis，预览共享已有媒体卷。增量迁移和回填由数据库级启动锁串行化，不清库。部分存量耦合（例如封禁/删除用户后清理会话关系、Chat 查询用户状态）仍直接访问共享库，暂未做每服务独立数据库。
- 当前每个环境只部署一个 Chat 实例。多实例前需解决在线连接路由、跨节点推送和单账号连接管理，不能仅复制进程。

### 动态提醒与一对一通话更新

- 动态点赞、评论和对应的提醒在同一事务提交。启动时 AutoMigrate 新增 `moment_notification` 表，不清理原数据，也不为历史互动补发提醒。
- 在线红点由 Chat 的 WebSocket 提示刷新；离线、漏收或重连后，从 Moment 的受保护提醒接口重新查询。推送只包含动态 ID，不包含评论正文。
- 新版一对一通话在原 WebRTC 信令中附带通话 ID，用于忽略已结束通话的迟到信令。发布此版本时同时更新前端和后端，通话双方刷新页面后使用。

## 回归测试

使用本机隔离的 `*_auth_test` 数据库、独立 Redis DB 和 Kafka Topic。分别启动两种消息模式的 Chat，运行：

```sh
XIAOTAO_TALK_CONFIG=/path/to/isolated-test.toml XIAOTAO_E2E_URL=https://127.0.0.1:8000 \
  go test -v -tags=integration -count=1 ./test/e2e/...
```
