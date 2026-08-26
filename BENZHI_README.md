基于 Go 实现的 ColumnFlow 项目，一款石化精馏塔进料、回流、再沸与泄压联控服务。

服务通过 JSON API 管理生产 campaign、设备状态、分析证据、产品侧线、共享回流能力与停车恢复。事件写入本地文件日志，快照通过原子替换保存，不依赖外部数据库。

使用 `go run ./cmd/columnflow` 启动，默认监听 `127.0.0.1:21246`。健康检查位于 `/healthz`，核心查询位于 `/api/operations`、`/api/equipment`、`/api/interlocks` 与 `/api/incidents`。

离线构建使用 `go build -mod=vendor ./...`。容器镜像通过 `docker build -f benzhi.Dockerfile -t columnflow:local .` 构建。
