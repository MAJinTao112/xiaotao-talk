# xiaotao talk 分层压测

本目录提供三套互相独立的压测入口，覆盖框架、业务接口和实时消息链路：

```text
HTTP       压测 HTTPS -> Gin -> gRPC -> Redis/MySQL
RPC        绕过 Gin，直接压测 User / Chat 对应的 gRPC 业务接口
WebSocket  压测 WSS -> Kafka/Channel -> MySQL -> WebSocket 回显
```

所有工具统一输出：总请求数、成功数、失败数、错误率、QPS、P50、P95、P99 和最大延迟，并可保存 JSON 结果。

## 安全要求

- 只在本地、测试服务器或专用压测环境运行。
- HTTP/RPC 默认只调用只读接口，不会调用注册、短信、删除、禁用等接口。
- WebSocket 压测会真实写入消息表，消息内容带唯一 `load-<run-id>-` 前缀；运行结束会打印只清理本轮数据的 SQL。
- 不要对没有授权的公网服务进行压测。
- `-insecure=true` 仅用于本地自签名证书；正式测试应配置可信证书并设置 `-insecure=false`。

## 前置条件

确认以下服务已经启动：

```text
MySQL
Redis
etcd
Kafka（messageMode=kafka 时）
xiaotao talk RPC 服务 :9100
xiaotao talk Gin 网关 :8000
```

测试数据中应存在：

```text
U_RPC_TEST_001
U_RPC_TEST_002
```

先在隔离的本机 `*_auth_test` 数据库上确认端到端用例通过：

```bash
XIAOTAO_E2E_URL=https://127.0.0.1:8000 go test -count=1 -tags=integration ./test/e2e -v
```

## 1. HTTP 完整链路

同时轮询用户、联系人、群组、会话和消息五类只读接口：

运行前在本地环境设置 `XIAOTAO_LOAD_PHONE`、`XIAOTAO_LOAD_PASSWORD`，并用 `-user` 指定该测试账号的 UUID。默认场景中的群组列表接口需要测试管理员权限。

```bash
go run ./test/load/http \
  -c 50 \
  -d 60s \
  -warmup 5s \
  -base-url https://127.0.0.1:8000 \
  -output test/load/results/http-c50.json
```

只测试指定领域：

```bash
go run ./test/load/http \
  -c 50 \
  -d 60s \
  -scenarios user,message
```

关键参数：

```text
-c             并发工作协程数量
-d             正式统计时长
-warmup        预热时长，预热数据不进入结果
-timeout       单请求超时
-scenarios     all 或 user,contact,group,session,message
-user/-peer    已存在的测试用户
-output        可选 JSON 报告路径
```

## 2. gRPC 直连

该测试绕过 HTTPS 和 Gin，直接测 gRPC 服务端和存储层，地址由 etcd 发现。

使用与本机测试进程相同的签名密钥（见项目 README），不要对生产环境运行。默认场景含管理员接口，全部运行时需把 `-user` 指向隔离环境的管理员；或用 `-scenarios user,contact,session,message` 跳过群组管理列表。

```bash
go run ./test/load/rpc \
  -c 50 \
  -clients 1 \
  -d 60s \
  -warmup 5s \
  -etcd 127.0.0.1:2379 \
  -output test/load/results/rpc-shared-client.json
```

`-clients=1` 模拟网关每个业务目标使用一个共享 gRPC ClientConn。可以用多客户端做对照：

```bash
go run ./test/load/rpc \
  -c 50 \
  -clients 50 \
  -d 60s \
  -output test/load/results/rpc-50-clients.json
```

报告需注明客户端数量、并发数、持续时间和实际执行的场景。

## 3. WebSocket/Kafka 消息链路

下面的命令建立 50 个连接，每个连接每秒发送 1 条文本消息，持续 60 秒：

```bash
go run ./test/load/websocket \
  -connections 50 \
  -rate 1 \
  -d 60s \
  -settle 3s \
  -ack-timeout 5s \
  -url wss://127.0.0.1:8000/wss \
  -accounts /path/to/local-test-accounts.json \
  -receiver U_RPC_TEST_002 \
  -payload-bytes 128 \
  -output test/load/results/ws-c50-r1.json
```

`message_roundtrip` 延迟从客户端发送开始，到消息经过 Kafka/Channel、数据库落库并由 WebSocket 回显为止。

账号文件为 JSON 数组，每项含 `telephone` 和 `password`，只放本地，不提交。每个连接需要一个不同的测试账号，并已和接收方建立好友关系；工具会先登录并打开实际会话。大量连接的登录准备阶段会受 IP 登录限流约束。

消息内容包含本轮前缀：

```text
load-20261110T120000-
```

测试结束后会打印类似清理语句：

```sql
DELETE FROM message WHERE content LIKE 'load-20261110T120000-%';
```

先核对前缀，只执行工具打印的本轮 SQL，不要使用不带 run-id 的宽泛条件。

## 推荐测试矩阵

每档至少运行三次，记录中位结果，不要只保留最好的一次。

```text
HTTP/RPC：并发 1、10、50、100，各 60 秒
WebSocket：连接 10、50、100、500
消息速率：每连接 1、5、10 条/秒
消息大小：128 B、1 KiB、16 KiB
```

顺序建议：

```text
预热 5~10 秒
低压基线
逐级增加并发
找到 P99 或错误率明显恶化的拐点
停止流量后观察系统能否恢复
```

## 服务器监控

压测时至少同时观察：

```bash
docker stats
```

建议记录：

```text
Gin 与 RPC 进程 CPU、内存、Goroutine
MySQL 连接数、慢查询
Redis 命中率、延迟
Kafka consumer lag
服务器网络吞吐
```

压测发起端最好放在另一台机器，否则发压程序会与被测服务争抢 CPU 和网络。

正式采集结果前还应设置 `GIN_MODE=release`，并把应用的逐请求 Debug/Info 日志调到 Warn 或更高；大量控制台和文件日志会显著拉低结果。调日志属于运行环境准备，不要为了压测删除错误日志。

## 结果解读

优先看四个指标：

```text
ERROR%  是否出现失败
QPS     实际吞吐
P95     大部分用户的体验
P99     尾延迟和系统抖动
```

不要只写“QPS 很高”。一份可信报告还应包含：机器配置、数据量、并发数、持续时间、是否预热、消息模式、客户端数量、错误率和 CPU/内存峰值。
