# AGENTS

给写这个仓库的 agent / 开发者看。用户说明在 `README.md`，不要把发版流程写回 README。

## 命令

在仓库根目录执行（需要 `go.mod`）：

```bash
make dev      # go run .
make build    # 编译 ./intranet-drop
make release  # 发版（见下）
```

不要 `go run ./main.go`，会漏掉同包其它 `.go`。

## 版本与发版

- 版本只写在根目录 `VERSION`，形如 `0.1.1`，不要 `v` 前缀。
- 通过 `//go:embed VERSION` 打进二进制。「关于」页走 `/api/config` 的 `version`，不要在前端或 Go 里写死。
- 不要手打 `git tag`，也不要给 `make release` 传版本号。

流程：

1. 先改 `VERSION`（例如 `0.1.1` → `0.1.2`）。
2. 其它改动先自己 commit。工作区除 `VERSION` 外必须干净。
3. `make release`

`VERSION` 相对 git 没有变化时，release 会退出并提示去改这个文件，不会自动升版本。文件改过之后会提交、打 `v0.1.2`、push。`.github/workflows/publish-image.yml` 在 `v*` tag 上并行构建 `linux/amd64`、`linux/arm64`、`linux/arm/v7`，推到 `ghcr.io/zeke-chin/intranet-drop`。

## 结构

- Go，无 CGO。SQLite（`modernc.org/sqlite`）在 `data/drop.db`，上传文件在 `data/files/`。
- `main.go` HTTP；`config.go` 读 `.env` / 环境变量；`store.go` 存储与配额清理；`hub.go` WebSocket。
- 前端是嵌入的 `web/`（`index.html` / `app.js` / `styles.css`），不要引入 Vue/npm。
- 不要提交 `.env`、`data/`、生成的二进制。

## 配置与 Docker

- 配置只用 `.env` / 环境变量，不要加回 `config.json`。镜像里不要写死限额类 `ENV`。
- 新增配置项时同步改 `.env.example`、`docker-compose.yml`（若需注入）和 `README.md` 表格。
- `HOST` 只允许 `127.0.0.1` 或 `0.0.0.0`。
- `docker-compose.yml` 用 GHCR 镜像，不要 `build:`。容器内固定 `HOST=0.0.0.0`、`PORT=8080`、`DATA_DIR=/data`；宿主机端口只映射 `.env` 的 `PORT`，数据挂 `./data:/data`。

## 过期与配额

- `DATA_QUOTA`：data 目录占用上限（如 `20M`、`1G`）。未超出时不清理过期内容。
- `FILE_EXPIRE`：单位是**天**。仅当占用超过配额时，才按到期时间清理。
- 占用展示在剪贴板列表上方（已用 / 总量 / 百分比），发送区只提示单文件限制，不要再写总容量。

## 代码

- Go 用 `gofmt`，导出标识符 `PascalCase`，未导出 `camelCase`。
- `web/` 两个空格缩进，原生 JS/CSS。
- 提交用简短 Conventional Commits（`feat:` / `fix:` / `docs:` / `ci:` / `chore:`）。
