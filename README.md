# 教育课程示例

本项目用公共 SDK 开发 `edu-course`。服务把课程按租户写入 MySQL，通过 SDK 的审计生产者向平台镜像 `base-audit` 发送 gRPC 事件。Collector 在本地以双向 TLS 接收事件并输出到 Docker 日志。更新事件采集课程标题，排除可能含个人信息的教师备课备注。

仓内保存业务表、生成的业务 PB/Ent/Wire 和业务源码。go.mod 直接锁定一个公共模块 `github.com/zhixingdx/public` 的预览提交，API、pkg 和 Ent 一起升级。正式版本发布后可通过 `go get github.com/zhixingdx/public@vX.Y.Z` 选择对应标签。

## 启动与验收

需要 Go 1.26、Docker Compose、OpenSSL 和平台交付的 base-audit 镜像。平台可通过镜像仓库或 `docker save` / `docker load` 提供镜像。本机演练镜像名为 `local/oipivot-base-audit:sdk-preview`，部署到其他环境可用 `AUDIT_IMAGE` 指定镜像或 digest。当前仓内的业务代码可直接编译。

```sh
./scripts/up.sh
./scripts/verify.sh
docker compose --env-file out/runtime/compose.env ps
```

脚本按 Docker 服务端架构编译业务程序、构建 scratch 镜像，并启动课程、审计、Collector、MySQL 和 Redis。首次启动在忽略目录生成演练凭据与证书，后续启动沿用同一数据卷。可设置 `MYSQL_IMAGE`、`REDIS_IMAGE`、`COLLECTOR_IMAGE` 使用本地镜像。课程 gRPC 绑定随机回环端口，其他服务仅在 Compose 网络内通信。验收使用受信业务调用方的租户上下文；员工端 HTTP 与 IAM 属于独立部署场景。

验收创建、读回、修改一门课程，同时检查缺租户写入和跨租户读取的拒绝结果。随后按该课程 ID 和租户核对真实审计更新事件、课程标题和教师备课备注排除。保留数据停止演练可运行 `docker compose --env-file out/runtime/compose.env down`。

## 修改业务表并重新生成

从 [public](https://github.com/zhixingdx/public) 安装与 SDK 匹配的 Yimoka，把安装目录加入 PATH。首次正式 Release 前，在已取得本地二进制制品的机器上可执行以下命令。

```sh
YIMOKA_ASSET_DIR="$HOME/code/public/dist" sh "$HOME/code/public/install.sh" v0.1.0
export PATH="$HOME/.local/bin:$PATH"
yimoka version
```

修改 `backend/edu/course/tables/course.go` 后运行以下命令。Yimoka 调用 Go 工具链和版本锁定的 Buf/插件。业务 Proto 的 Go 路径属于 demo，平台公共类型从下载的 API 模块解析。DB 与审计连接从部署配置注入。

```sh
cd backend/edu/course
yimoka gen --backend-only -c config.yaml
go tool wire ./cmd/app
go test ./...
```

新增教育服务时，在 `backend/edu/<name>/` 下维护自己的 `tables/` 与 `config.yaml`。参照课程服务填写 serviceType、serviceName、package 和 PB 路径，同一个 Yimoka 即可按各服务的配置生成。

## 前端公共包示例

[课程标签预览](frontend/shared/README.md)从 npm 安装固定版本 `@yimoka/shared@0.1.1`，用 `strToOptions` 驱动下拉选项。可独立启动。
