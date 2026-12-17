# xiaotao talk

使用 Go 和 Vue 3 的即时通讯项目，支持好友与群组、实时聊天、图片和文件消息、好友动态和一对一音视频通话。

## 主要功能

- **一对一通话「小桃夜谈」**：桌面和手机适配，支持静音、关闭摄像头、多摄像头设备切换镜头。挂断后回到聊天并提示「通话已结束」，旧通话的迟到信令不会重新打开面板。暂不支持群视频。
- **好友动态与互动提醒**：动态下可查看点赞名单和评论者。发布者在线时会看到未读红点，离线期间的互动也能在下次登录后查看；点击提醒可定位到动态或对应评论。
- **消息可靠性**：支持 Kafka / Channel 两种模式，复用消息处理；支持未读、撤回、重复落库防护和断线后的增量同步。
- **聊天记录与群提及**：在会话顶部打开聊天记录，按需翻页、搜索正文或附件名，点击结果查看消息上下文。群聊输入 `@` 可选择成员，被提及的人能在会话列表看到单独的未读提示。

## GoLand 本地开发

在项目根目录运行 `docker compose -f deploy/docker-compose.dev.yml up -d --wait`。这个配置只启动 MySQL、Redis、etcd 和 Kafka，不构建前后端镜像。

首次启动先生成本地签名密钥（只执行一次，不提交此文件）：

```sh
test -s configs/jwt.local.key || (umask 077; openssl rand -hex -out configs/jwt.local.key 32)
```

首次下载时，将 `configs/config.toml` 复制为 `configs/config_local.toml`，填入开发 MySQL、Redis 配置；准备 `certs/server.crt` 和 `certs/server.key`。如果已有本地配置和证书，不用覆盖。

在 GoLand 中把工作目录设为项目根目录，分别运行 [User](cmd/user/main.go)、[Chat](cmd/chat/main.go)、[Moment](cmd/moment/main.go)，再运行 [Gin 网关](cmd/gateway/main.go)。它们读取 `configs/config_local.toml`，通过 `127.0.0.1` 连接开发容器。

前端在 `web/chat-server` 中运行 `npm run serve`；通过 HTTPS 打开 `https://127.0.0.1:8080/login`。本地代理让浏览器的 API 和 WebSocket 使用同一个站点。

## 整套 Docker 预览（另一种运行方式）

启动 Docker Desktop，准备好项目根目录中的 `certs/server.crt` 和 `certs/server.key`（容器内的 HTTPS 网关需要它们），然后运行：

```sh
docker compose -f deploy/docker-compose.preview.yml up -d --build --wait
```

打开 [本地登录页](https://127.0.0.1:8081/login)。预览仅监听本机，有独立的数据库和文件卷；修改 `web/chat-server/src` 后会热更新。用 `docker compose -f deploy/docker-compose.preview.yml stop` 暂停预览，数据会保留。

## 登录与权限

密码/短信登录成功后签发 30 分钟 JWT，只通过 `HttpOnly`、`Secure` Cookie 发送；不自动续期。Redis 为每个用户保存最新会话 ID，再次登录会撤销旧会话。普通接口和 WebSocket 均验证会话，退出、封禁和密码重置会撤销会话并关闭在线连接。

已有 bcrypt 密码仍可使用。遗留明文密码不会被接受，可通过「验证码登录 → 忘记密码」重置（需要配置可用的短信服务）。启动时给四个 Go 进程提供同一份随机密钥（`XIAOTAO_TALK_JWT_SECRET_FILE` 或 `XIAOTAO_TALK_JWT_SECRET`），不要公开内部 HTTP、gRPC、etcd 或数据库端口。反向代理需保留请求 Host，让页面、API 和 `/wss` 同源。

## 后端怎么工作

- **业务请求**：浏览器仍通过 HTTPS 请求 Gin；网关通过 gRPC、etcd 调用 User、Chat、Moment 三个独立业务进程。
- **实时消息**：网关将 WebSocket 连接代理到 Chat。Chat 通过 Kafka 或进程内 Channel 接收消息，再由共用的处理器落库、更新缓存并推送给在线用户。Kafka 使用规范化会话键做分区键。
- **音视频通话**：WebSocket 转发 WebRTC 信令。音视频媒体由浏览器直连，必要时经配置好的 Coturn 中转，不经过聊天消息队列。
- **动态提醒**：Moment 服务在互动事务中保存提醒，Chat 通过 WebSocket 提示在线客户端刷新。提醒和已读状态保存在 MySQL，未登录或漏收推送不会丢失已保存的提醒。

本地启动、配置和验证见 [RPC 与 Kafka 集成说明](docs/RPC_INTEGRATION.md)。压力测试的启动方式和指标见 [分层压测说明](test/load/README.md)。

## 更新现有部署

前端静态资源与四个 Go 进程一起更新。保留既有数据库、媒体目录、JWT 密钥和 HTTPS 配置；启动时 AutoMigrate 自动增加 `moment_notification` 表，无需手动建表，不为旧互动补发提醒。

上线聊天记录和群提及时需要同步更新网关与 Chat 服务：新历史接口通过 gRPC 调用 Chat，AutoMigrate 会为原有 `message` 表新增可空的 `mention_ids` 字段，无需清空或手动回填历史消息。

前端重新构建时保留既有的 `VUE_APP_TURN_*` 和 `VUE_APP_ICE_TRANSPORT_POLICY` 配置。客户端 TURN 凭证会进入浏览器包，不要把 TURN 服务端签名密钥放在这些变量里。部署后，通话双方先刷新页面，让两端都使用带通话 ID 的新版信令。

## 主要目录

- [cmd/gateway](cmd/gateway)：HTTPS 网关及 WebSocket 代理入口。
- [cmd/user](cmd/user)、[cmd/chat](cmd/chat)、[cmd/moment](cmd/moment)：独立业务进程。
- [proto/user.proto](proto/user.proto)、[proto/chat.proto](proto/chat.proto)、[proto/moment.proto](proto/moment.proto)：对应三个业务进程的 gRPC 契约。
- [internal/service/chat](internal/service/chat)：实时消息链路与在线连接管理。
- [web/chat-server](web/chat-server)：Vue 前端。

## 来源与许可

本项目基于上游 [KamaChat](https://github.com/youngyangyang04/KamaChat) 二次开发，沿用 [GPL-3.0 许可](LICENSE)。
