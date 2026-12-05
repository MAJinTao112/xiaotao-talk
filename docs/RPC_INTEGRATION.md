# xiaotao talk × T-RPC-Go × Kafka

xiaotao talk 已把普通 JSON 业务接口接入自研 `T-RPC-Go`。实时聊天支持 Kafka 与内存 Channel 两种可切换传输，默认使用 Kafka；两种模式复用同一套落库、缓存和推送逻辑。

## 架构

```text
Vue
 ├─ HTTPS → Gin API Gateway
 │           ├─ T-RPC-Go → UserService
 │           ├─ T-RPC-Go → ContactService
 │           ├─ T-RPC-Go → GroupService
 │           ├─ T-RPC-Go → SessionService
 │           └─ T-RPC-Go → MessageService
 │                         └─ GORM / Redis → MySQL
 └─ WebSocket ┬→ Kafka(chat_message, 3 partitions) → Consumer ┐
              └→ Channel(单进程内存队列)                     ├→ 共享消息处理器
                                                             └→ MySQL + Redis + WebSocket push
```

五个领域服务当前注册在同一个 RPC 进程、同一个 `9100` 端口；这是可拆分的模块化部署，不等同于五个独立微服务实例。

文件和头像上传仍由 Gin 直接处理，因为当前 T-RPC-Go 只支持普通请求/响应，不支持文件流。WebSocket 连接和 WebRTC 信令也保留在网关实时链路中。

## RPC 调用协议

网关使用 etcd 发现服务，再通过 T-RPC-Go 的 TCP 长连接调用统一 `Call` 方法：

```json
{
  "operation": "GetUserInfo",
  "payload": {"uuid": "U_RPC_TEST_001"}
}
```

响应统一为：

```json
{
  "message": "获取用户信息成功",
  "code": 200,
  "data": {}
}
```

RPC 是强依赖：网关启动时必须连接 etcd，调用失败不会静默回退成本地 Service。

## Kafka 消息链路

- `messageMode = "kafka"` 使用 Kafka 主链路；`messageMode = "channel"` 使用单进程内存队列。
- Producer 使用 `RequiredAcks=all`。
- Kafka Key 使用 `session_id`，同一会话进入相同分区并保持分区内有序。
- Consumer Group 为 `chat`，负责消息落库和在线 WebSocket 推送。
- 本地开发 Topic 为 `chat_message`，默认 3 个分区。

## 本地启动

Go 会通过 `go.mod` 下载已发布的框架版本。网关和 RPC 服务使用 [README 中的同一份本地签名密钥](../README.md#goland-本地开发)。

```bash
# 1. 基础设施
docker compose -f deploy/docker-compose.dev.yml up -d

# 2. RPC 领域服务
go run ./cmd/rpc_service

# 3. HTTPS / WebSocket 网关（另开终端）
go run ./cmd/gateway
```

本地配置位于 `configs/config_local.toml`；也可以通过 `XIAOTAO_TALK_CONFIG` 指定其他配置文件。网关使用 `certs/server.crt` 与 `certs/server.key`。

## 快速验证

```bash
# 确认五个服务已注册
docker compose -f deploy/docker-compose.dev.yml exec -T etcd etcdctl get /T-RPC-Go/services/ --prefix

# 确认受保护接口未登录返回 401；登录后用浏览器访问同一接口
curl -k https://127.0.0.1:8000/user/getUserInfo \
  -H 'Content-Type: application/json' \
  -d '{}'

# 确认 Kafka Topic 与 3 个分区
docker compose -f deploy/docker-compose.dev.yml exec -T kafka /opt/kafka/bin/kafka-topics.sh \
  --bootstrap-server localhost:9092 \
  --describe --topic chat_message

# RPC 五领域 + WebSocket/Kafka/落库/回显自动化集成测试
# 仅使用隔离的本机 *_auth_test 数据库，测试会创建临时账号和消息
XIAOTAO_TALK_CONFIG=/path/to/isolated-test.toml XIAOTAO_E2E_URL=https://127.0.0.1:8000 \
  go test -tags=integration ./test/e2e -v
```

将 `configs/config_local.toml` 的 `messageMode` 分别设置为 `channel` 和 `kafka` 后重启网关，可用同一条集成测试验证两套传输。消息落库、Redis 缓存、单聊/群聊推送和 WebRTC 信令处理统一位于 `internal/service/chat/message_processor.go`。

## 配置

| 配置 | 作用 |
| --- | --- |
| `rpcConfig.enabled` | 必须为 `true` |
| `rpcConfig.etcdEndpoints` | etcd 服务发现地址 |
| `rpcConfig.listenAddr` | RPC 服务监听地址 |
| `rpcConfig.advertiseAddr` | 注册到 etcd、供网关连接的地址 |
| `rpcConfig.registryTTL` | etcd 租约秒数 |
| `rpcConfig.clientTimeoutSeconds` | 完整 RPC 请求超时 |
| `kafkaConfig.messageMode` | `kafka` 或 `channel`，默认推荐 Kafka |
| `kafkaConfig.hostPort` | Kafka Broker 地址 |

跨容器或跨服务器部署时，`advertiseAddr`、etcd、Kafka、MySQL 和 Redis 地址不能写 `127.0.0.1`，应改为网关可访问的容器名或内网地址。

## 当前边界

- RPC 使用网关请求签名，传输层仍未启用 TLS；只能在受控内网使用。暂不支持链路追踪和代码生成。
- Kafka 消费尚未实现 DLQ、幂等键与数据库/Kafka 事务。
- 多网关实例需要额外的用户在线路由或独立推送服务，避免消息被不持有目标 WebSocket 的实例消费。
