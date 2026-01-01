.DEFAULT_GOAL := build

# Update GoFrame and its CLI to latest stable version.
.PHONY: up
up: cli.install
	@gf up -a

# Build binary using configuration from hack/config.yaml.
.PHONY: build
build: cli.install
	@gf build -ew

# Build Linux (CentOS) binary.
.PHONY: build-linux
build-linux:
	@echo "开始编译 Linux (CentOS) 版本..."
	@GOOS=linux GOARCH=amd64 go build -o node-linux main.go
	@echo "编译完成！输出文件: node-linux"
	@ls -lh node-linux 2>/dev/null || echo "文件已生成: node-linux"

# Build Linux (CentOS Stream 10) binary with static linking.
.PHONY: build-centos10
build-centos10:
	@echo "开始编译 CentOS Stream 10 版本（静态链接）..."
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o node-centos10 main.go
	@echo "编译完成！输出文件: node-centos10"
	@ls -lh node-centos10 2>/dev/null || echo "文件已生成: node-centos10"

# Build Linux (CentOS Stream 10) binary with dynamic linking.
.PHONY: build-centos10-dynamic
build-centos10-dynamic:
	@echo "开始编译 CentOS Stream 10 版本（动态链接）..."
	@GOOS=linux GOARCH=amd64 go build -o node-centos10-dynamic main.go
	@echo "编译完成！输出文件: node-centos10-dynamic"
	@ls -lh node-centos10-dynamic 2>/dev/null || echo "文件已生成: node-centos10-dynamic"

# Build Windows binary.
.PHONY: build-windows
build-windows:
	@echo "开始编译 Windows 版本..."
	@GOOS=windows GOARCH=amd64 go build -o node.exe main.go
	@echo "编译完成！输出文件: node.exe"

# Build all platforms.
.PHONY: build-all
build-all: build-linux build-windows
	@echo "所有平台编译完成！"

# Build CentOS Stream 10 Docker image.
.PHONY: image-centos10
image-centos10:
	@echo "开始构建 CentOS Stream 10 Docker 镜像..."
	@docker build -f manifest/docker/Dockerfile.centos10 -t node-centos10:latest .
	@echo "Docker 镜像构建完成！"

# Parse api and generate controller/sdk.
.PHONY: ctrl
ctrl: cli.install
	@gf gen ctrl

# Generate Go files for DAO/DO/Entity.
.PHONY: dao
dao: cli.install
	@gf gen dao

# Parse current project go files and generate enums go file.
.PHONY: enums
enums: cli.install
	@gf gen enums

# Generate Go files for Service.
.PHONY: service
service: cli.install
	@gf gen service


# Build docker image.
.PHONY: image
image: cli.install
	$(eval _TAG  = $(shell git rev-parse --short HEAD))
ifneq (, $(shell git status --porcelain 2>/dev/null))
	$(eval _TAG  = $(_TAG).dirty)
endif
	$(eval _TAG  = $(if ${TAG},  ${TAG}, $(_TAG)))
	$(eval _PUSH = $(if ${PUSH}, ${PUSH}, ))
	@gf docker ${_PUSH} -tn $(DOCKER_NAME):${_TAG};


# Build docker image and automatically push to docker repo.
.PHONY: image.push
image.push: cli.install
	@make image PUSH=-p;


# Deploy image and yaml to current kubectl environment.
.PHONY: deploy
deploy: cli.install
	$(eval _TAG = $(if ${TAG},  ${TAG}, develop))

	@set -e; \
	mkdir -p $(ROOT_DIR)/temp/kustomize;\
	cd $(ROOT_DIR)/manifest/deploy/kustomize/overlays/${_ENV};\
	kustomize build > $(ROOT_DIR)/temp/kustomize.yaml;\
	kubectl   apply -f $(ROOT_DIR)/temp/kustomize.yaml; \
	if [ $(DEPLOY_NAME) != "" ]; then \
		kubectl patch -n $(NAMESPACE) deployment/$(DEPLOY_NAME) -p "{\"spec\":{\"template\":{\"metadata\":{\"labels\":{\"date\":\"$(shell date +%s)\"}}}}}"; \
	fi;


# Parsing protobuf files and generating go files.
.PHONY: pb
pb: cli.install
	@gf gen pb

# Generate protobuf files for database tables.
.PHONY: pbentity
pbentity: cli.install
	@gf gen pbentity