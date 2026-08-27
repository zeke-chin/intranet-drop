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

## Docker

```bash
cp .env.example .env
docker compose up -d --build
```

Compose 会读同目录 `.env`。`PORT` 只表示映射到宿主机的端口，容器内固定 8080。

构建用 `golang:1.23-alpine`，运行用 `alpine`。

## 致谢

界面和交互参考了 [TransparentLC/cloud-clipboard](https://github.com/TransparentLC/cloud-clipboard)。
