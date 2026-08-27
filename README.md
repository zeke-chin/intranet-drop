# 内网投递

局域网文本 / 图片 / 文件投递。无需登录。到期自动删除。

- 元数据：SQLite（纯 Go，无 CGO）
- 文件本体：磁盘 `data/files/`
- 前端打进二进制，单文件部署

## 运行

复制 `.env.example` 为 `.env` 后按需修改，然后：

```bash
CGO_ENABLED=0 go build -ldflags="-s -w" -o intranet-drop .
./intranet-drop
```

打开 `http://主机:8080`。

也可以不建 `.env`，直接导出环境变量；已存在的环境变量优先于 `.env`。

| 环境变量 | 默认 | 含义 |
|---|---|---|
| `HOST` | `0.0.0.0` | 监听地址，仅 `127.0.0.1` 或 `0.0.0.0` |
| `PORT` | `8080` | 端口 |
| `DATA_DIR` | `./data` | 库和文件目录 |
| `DATA_QUOTA` | `1G` | data 目录占用上限，支持 `20M` / `55MB` / `1G`。未超出时不过期，超出后才按 `FILE_EXPIRE` 清理 |
| `TEXT_LIMIT` | `16384` | 文本最大长度（字符） |
| `FILE_EXPIRE` | `1` | 过期时间（天），仅在超出 `DATA_QUOTA` 时生效 |
| `FILE_CHUNK` | `1048576` | 上传分片 / 解析缓冲（字节），不超过 5 MB |
| `FILE_LIMIT` | `104857600` | 单文件大小限制（字节） |

交叉编译（无 CGO）：

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o intranet-drop-arm64 .
```

## Docker Compose

镜像：`ghcr.io/zeke-chin/intranet-drop:latest`（含 `linux/amd64`、`linux/arm64`、`linux/arm/v7`，Docker 会按机器自动选）。

1. 准备配置：

```bash
cp .env.example .env
```

按需改 `.env`。Compose 会读同目录这份文件。其中 `PORT` 只表示映射到宿主机的端口，容器内固定 8080；`HOST` 和 `DATA_DIR` 在容器里会被覆盖成 `0.0.0.0` 和 `/data`。数据写在项目下的 `./data`。

2. 拉镜像并启动：

```bash
docker compose pull
docker compose up -d
```

浏览器打开 `http://本机IP:8080`（或你在 `.env` 里改过的端口）。

3. 常用命令：

```bash
docker compose logs -f      # 看日志
docker compose ps           # 是否在跑
docker compose pull && docker compose up -d   # 更新到最新镜像
docker compose down         # 停止；./data 会保留
```

如果 `docker compose pull` 提示 unauthorized，先登录 GitHub Container Registry：

```bash
echo YOUR_GH_TOKEN | docker login ghcr.io -u YOUR_GITHUB_USER --password-stdin
```

也可以指定版本，把 `docker-compose.yml` 里的 `latest` 换成 tag，例如 `v0.1.0`。

## 致谢

界面和交互参考了 [TransparentLC/cloud-clipboard](https://github.com/TransparentLC/cloud-clipboard)。
