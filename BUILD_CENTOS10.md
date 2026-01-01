# CentOS Stream 10 构建指南

本文档说明如何为 CentOS Stream 10 编译 node 项目。

## 构建方式

### 方式一：交叉编译（推荐，在 Windows 上）

#### 使用 PowerShell 脚本

```powershell
# 静态链接构建（推荐，无需运行时依赖）
.\build-centos10.ps1 static

# 动态链接构建
.\build-centos10.ps1 dynamic
```

#### 使用 Bash 脚本（Git Bash 或 WSL）

```bash
# 添加执行权限
chmod +x build-centos10.sh

# 静态链接构建（推荐）
./build-centos10.sh static

# 动态链接构建
./build-centos10.sh dynamic
```

#### 使用 Makefile

```bash
# 静态链接构建
make build-centos10

# 动态链接构建
make build-centos10-dynamic
```

#### 手动构建

```powershell
# 静态链接（推荐）
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o node-centos10 main.go

# 动态链接
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -o node-centos10-dynamic main.go
```

### 方式二：Docker 构建（推荐，确保兼容性）

#### 使用 Dockerfile 构建镜像

```bash
# 构建 Docker 镜像
docker build -f manifest/docker/Dockerfile.centos10 -t node-centos10:latest .

# 从镜像中提取二进制文件
docker create --name temp-container node-centos10:latest
docker cp temp-container:/app/node ./node-centos10
docker rm temp-container
```

#### 使用 Makefile

```bash
make image-centos10
```

### 方式三：在 CentOS Stream 10 上直接编译

如果您的开发环境是 CentOS Stream 10，可以直接编译：

```bash
# 安装 Go 1.24+
wget https://go.dev/dl/go1.24.11.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.11.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# 编译
go build -o node-centos10 main.go
```

## 构建选项说明

### 静态链接 vs 动态链接

- **静态链接** (`static`): 
  - 优点：无需安装运行时库，可移植性强
  - 缺点：文件较大
  - 推荐用于生产环境

- **动态链接** (`dynamic`):
  - 优点：文件较小
  - 缺点：需要目标系统有相应的运行时库
  - 适用于开发环境

## 验证构建结果

### 检查文件类型

```bash
# Linux/Mac
file node-centos10

# 应该显示: ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked, ...

# Windows (使用 Git Bash)
file node-centos10
```

### 检查 ELF 信息

```bash
readelf -h node-centos10 | grep -E "Class|Machine|OS/ABI"
```

### 在 CentOS Stream 10 上测试

```bash
# 上传到 CentOS Stream 10 服务器
scp node-centos10 user@centos-server:/path/to/destination/

# SSH 登录服务器
ssh user@centos-server

# 添加执行权限
chmod +x node-centos10

# 运行测试
./node-centos10
```

## 部署到 CentOS Stream 10

### 1. 复制文件

```bash
# 复制二进制文件
scp node-centos10 user@centos-server:/opt/node/

# 复制配置文件
scp -r manifest/config user@centos-server:/opt/node/manifest/

# 复制资源文件（如果有）
scp -r resource user@centos-server:/opt/node/
```

### 2. 设置权限

```bash
ssh user@centos-server
cd /opt/node
chmod +x node-centos10
chown -R node:node /opt/node
```

### 3. 创建 systemd 服务（可选）

创建 `/etc/systemd/system/node.service`:

```ini
[Unit]
Description=Node Service
After=network.target

[Service]
Type=simple
User=node
WorkingDirectory=/opt/node
ExecStart=/opt/node/node-centos10
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable node
sudo systemctl start node
sudo systemctl status node
```

## 常见问题

### Q: 构建失败，提示找不到 CGO 相关库

A: 使用静态链接构建，设置 `CGO_ENABLED=0`：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o node-centos10 main.go
```

### Q: 在 CentOS Stream 10 上运行提示 "No such file or directory"

A: 可能是动态链接库问题，使用静态链接重新构建，或检查依赖：

```bash
ldd node-centos10
```

### Q: 如何确认二进制文件是静态链接的？

A: 使用以下命令检查：

```bash
file node-centos10
# 应该显示 "statically linked"
```

或者：

```bash
ldd node-centos10
# 应该显示 "not a dynamic executable"
```

## 相关文件

- `build-centos10.sh` - Bash 构建脚本
- `build-centos10.ps1` - PowerShell 构建脚本
- `manifest/docker/Dockerfile.centos10` - CentOS Stream 10 Dockerfile
- `hack/hack.mk` - Makefile 构建目标

