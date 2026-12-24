# Go Short PostgreSQL

轻量级短链接服务镜像，使用 PostgreSQL 持久化数据，内置 `/docs` 接口说明页。

## 拉取镜像

```bash
docker pull jianboo/go-short-gpsql:latest
```

## 使用已有 PostgreSQL 运行

```bash
docker run -d \
  --name go-short \
  -p 8080:8080 \
  -e DOMAIN=short.example.com \
  -e API_SECRET= \
  -e POSTGRES_HOST=host.docker.internal \
  -e POSTGRES_PORT=5432 \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=go_short \
  jianboo/go-short-gpsql:latest
```

访问：

```bash
http://localhost:8080/docs
```

## 使用 Docker Compose 运行（已有 PostgreSQL）

```yaml
version: '3.8'

services:
  go-short:
    image: jianboo/go-short-gpsql:latest
    container_name: go-short
    ports:
      - "8100:8080"
    environment:
      - BASE_PATH=
      - DOMAIN=
      - CODE_LENGTH=4
      - API_SECRET=
      - POSTGRES_HOST=host.docker.internal
      - POSTGRES_PORT=5432
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=postgres
      - POSTGRES_DB=go_short
    restart: unless-stopped
```

启动：

```bash
docker compose up -d
```

访问：

```bash
http://localhost:8100/docs
```

## 使用 Docker Compose 运行（包含 PostgreSQL）

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:16-alpine
    container_name: go-short-postgres
    environment:
      - POSTGRES_DB=go_short
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=postgres
    volumes:
      - go_short_pg_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d go_short"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped

  go-short:
    image: jianboo/go-short-gpsql:latest
    container_name: go-short
    ports:
      - "8100:8080"
    environment:
      - BASE_PATH=
      - DOMAIN=
      - CODE_LENGTH=4
      - API_SECRET=
      - POSTGRES_HOST=postgres
      - POSTGRES_PORT=5432
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=postgres
      - POSTGRES_DB=go_short
    depends_on:
      postgres:
        condition: service_healthy
    restart: unless-stopped

volumes:
  go_short_pg_data:
    driver: local
```

启动：

```bash
docker compose up -d
```

访问：

```bash
http://localhost:8100/docs
```

## 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `PORT` | 服务端口 | `8080` |
| `DOMAIN` | 生成短链接时使用的域名，可填 `s.example.com` 或 `https://s.example.com` | 当前请求 Host |
| `BASE_PATH` | 短链接基础路径，例如 `/s/` | `/` |
| `POSTGRES_HOST` | PostgreSQL 主机 | `localhost` |
| `POSTGRES_PORT` | PostgreSQL 端口 | `5432` |
| `POSTGRES_USER` | PostgreSQL 用户名 | `postgres` |
| `POSTGRES_PASSWORD` | PostgreSQL 密码 | `postgres` |
| `POSTGRES_DB` | PostgreSQL 数据库名 | `go_short` |
| `POSTGRES_SSLMODE` | PostgreSQL SSL 模式 | `disable` |
| `CODE_LENGTH` | 短链接码长度 | `4` |
| `API_SECRET` | API Secret；为空时不限制，设置后创建短链接需要 `X-API-Secret` 请求头 | 空 |
| `DISABLE_UI` | 是否禁用前端界面；设为 `true` 时关闭 `/`、`/docs`、`/create`，仅提供接口访问 | `false` |

## 创建短链接

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com"}'
```

如果配置了 `API_SECRET`：

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -H "X-API-Secret: your-secret" \
  -d '{"url": "https://www.example.com"}'
```

响应示例：

```json
{
  "code": "abc1",
  "short_url": "http://localhost:8080/abc1",
  "url": "https://www.example.com",
  "visit_count": 0
}
```

访问短链接：

```bash
curl -L http://localhost:8080/abc1
```
