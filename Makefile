.PHONY: dev build clean help docker-build docker-tag docker-push docker-push-all docker-release

# 二进制文件名
BINARY_NAME=go-short
BIN_DIR=bin

# Docker 配置
DOCKER_IMAGE ?= jianboo/go-short-gpsql
DOCKER_TAG ?= latest

help: ## 显示帮助信息
	@echo "可用命令:"
	@echo "  make dev            - 开发模式运行服务（使用 air 热重载，自动加载 .env 文件）"
	@echo "  make build          - 编译项目到 $(BIN_DIR)/ 目录"
	@echo "  make clean          - 清理编译文件"
	@echo "  make docker-build   - 构建 Docker 镜像"
	@echo "  make docker-tag     - 标记本地 Docker 镜像"
	@echo "  make docker-push    - 推送 Docker 镜像到 Docker Hub（需要先 docker-login）"
	@echo "  make docker-push-all - 构建并推送镜像（一键操作）"
	@echo "  make docker-release - 构建并直接推送到 Docker Hub"
	@echo ""
	@echo "Docker 使用示例:"
	@echo "  make docker-release"
	@echo "  make docker-release DOCKER_TAG=v1.0.0"
	@echo "  make docker-release DOCKER_IMAGE=your-username/go-short-gpsql DOCKER_TAG=v1.0.0"
	@echo "  make help   - 显示帮助信息"

dev: ## 开发模式运行（使用 air 热重载）
	@echo "启动开发服务器（使用 air 热重载）..."
	@if ! command -v air > /dev/null; then \
		echo "错误: air 未安装，请先安装 air: go install github.com/cosmtrek/air@latest"; \
		exit 1; \
	fi
	@if [ -f .env ]; then \
		echo "加载 .env 文件..."; \
		set -a; . ./.env; set +a; air; \
	else \
		air; \
	fi

build: ## 编译项目
	@echo "编译项目..."
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/$(BINARY_NAME)-linux-amd64 main.go
	GOOS=darwin GOARCH=amd64 go build -o $(BIN_DIR)/$(BINARY_NAME)-darwin-amd64 main.go
	GOOS=darwin GOARCH=arm64 go build -o $(BIN_DIR)/$(BINARY_NAME)-darwin-arm64 main.go
	GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/$(BINARY_NAME)-windows-amd64.exe main.go
	@echo "编译完成！二进制文件在 $(BIN_DIR)/ 目录下"

clean: ## 清理编译文件
	@echo "清理编译文件..."
	@rm -rf $(BIN_DIR)
	@echo "清理完成！"

docker-build: ## 构建 Docker 镜像
	@echo "构建 Docker 镜像..."
	@echo "注意: 如果构建失败，请确保 Docker 支持多平台构建"
	docker build --platform linux/amd64 -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "构建完成！镜像名称: $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-tag: ## 标记 Docker 镜像
	@echo "标记 Docker 镜像..."
	docker tag $(BINARY_NAME):$(DOCKER_TAG) $(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "标记完成！镜像名称: $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-push: ## 推送 Docker 镜像到 Docker Hub
	@echo "推送 Docker 镜像到 Docker Hub..."
	@echo "请确保已经登录 Docker Hub (docker login)"
	docker push $(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "推送完成！镜像地址: https://hub.docker.com/r/$(DOCKER_IMAGE)"

docker-push-all: docker-build docker-push ## 构建并推送镜像（一键操作）
	@echo "完成！镜像已推送到 Docker Hub"
	@echo "镜像地址: https://hub.docker.com/r/$(DOCKER_IMAGE)"
	@echo "拉取命令: docker pull $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-release: ## 构建并直接推送 Docker 镜像
	@echo "构建并推送 Docker 镜像: $(DOCKER_IMAGE):$(DOCKER_TAG)"
	@echo "请确保已经登录 Docker Hub (docker login)"
	docker build --platform linux/amd64 -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	docker push $(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "完成！镜像已推送到 Docker Hub"
	@echo "镜像地址: https://hub.docker.com/r/$(DOCKER_IMAGE)"
	@echo "拉取命令: docker pull $(DOCKER_IMAGE):$(DOCKER_TAG)"
