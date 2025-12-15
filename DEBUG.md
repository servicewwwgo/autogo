# 调试配置说明

本文档说明如何配置和使用调试功能。

## VS Code 调试配置

项目已配置好 VS Code 调试环境，可以直接使用。

### 启动调试

1. **使用 F5 键**：直接启动调试
2. **使用调试面板**：
   - 按 `Ctrl+Shift+D` 打开调试面板
   - 选择调试配置（推荐使用 "Launch Node Server (Debug Mode)"）
   - 点击绿色播放按钮启动

### 可用的调试配置

1. **Launch Node Server**
   - 标准启动模式
   - 使用默认配置文件

2. **Launch Node Server (Debug Mode)**
   - 调试模式启动
   - 启用详细日志输出
   - 在集成终端显示输出

3. **Attach to Process**
   - 附加到正在运行的进程
   - 需要先启动程序，然后选择进程ID

4. **Debug Test**
   - 调试测试用例
   - 用于调试单元测试

### 调试技巧

#### 设置断点
- 在代码行号左侧点击设置断点
- 红色圆点表示断点已设置
- 程序运行到断点处会暂停

#### 调试控制
- **F5**: 继续执行
- **F10**: 单步跳过（Step Over）
- **F11**: 单步进入（Step Into）
- **Shift+F11**: 单步跳出（Step Out）
- **Shift+F5**: 停止调试

#### 查看变量
- **变量面板**: 查看当前作用域的所有变量
- **监视面板**: 添加表达式进行监视
- **调用堆栈**: 查看函数调用链

#### 调试控制台
- 可以在调试控制台中执行表达式
- 查看变量值
- 调用函数

## 日志配置

### 日志级别

在 `manifest/config/config.yaml` 中可以配置日志级别：

```yaml
logger:
  level: "all"  # all, dev, prod, none
```

- **all**: 显示所有日志（调试时推荐）
- **dev**: 开发环境日志
- **prod**: 生产环境日志（只显示错误和警告）
- **none**: 不显示日志

### 日志输出位置

- **控制台输出**: `stdout: true` 时输出到控制台
- **文件输出**: 日志文件保存在 `logs/` 目录下
- **日志格式**: `{datetime} {level} {content}`

### 环境变量

可以通过环境变量覆盖配置：

```bash
# Windows PowerShell
$env:GF_GCFG_FILE="manifest/config/config.yaml"
$env:GF_GLOG_LEVEL="all"

# Linux/Mac
export GF_GCFG_FILE=manifest/config/config.yaml
export GF_GLOG_LEVEL=all
```

## 常用调试命令

### 运行程序
```bash
go run .
```

### 构建程序
```bash
go build -o bin/node.exe .
```

### 运行测试
```bash
go test -v ./...
```

### 查看测试覆盖率
```bash
go test -cover ./...
```

## 调试 WebSocket 连接

### 使用浏览器开发者工具

1. 打开浏览器开发者工具（F12）
2. 切换到 Network 标签
3. 过滤 WS（WebSocket）连接
4. 查看 WebSocket 消息

### 使用 WebSocket 客户端工具

推荐工具：
- **Postman**: 支持 WebSocket 测试
- **WebSocket King**: 专门的 WebSocket 客户端
- **wscat**: 命令行工具

### 测试 WebSocket 连接

```bash
# 使用 wscat（需要先安装: npm install -g wscat）
wscat -c ws://localhost:8000/ws
```

## 调试 API 接口

### 使用 Swagger UI

1. 启动服务器
2. 访问 `http://localhost:8000/swagger`
3. 在 Swagger UI 中测试 API

### 使用 Postman

1. 导入 API 文档（从 `/api.json`）
2. 创建请求集合
3. 测试各个接口

### 使用 curl

```bash
# 获取节点列表
curl http://localhost:8000/api/node/list

# 获取标签页列表
curl http://localhost:8000/api/tab/list/{node_id}

# 执行指令
curl -X POST http://localhost:8000/api/instruction/{node_id}/{tab_id} \
  -H "Content-Type: application/json" \
  -d '{"instructions": [...]}'
```

## 常见问题

### 1. 断点不生效

- 确保使用 "Launch Node Server (Debug Mode)" 配置
- 检查代码是否被优化（确保使用 `-gcflags="-N -l"`）
- 重新编译程序

### 2. 日志不显示

- 检查配置文件中的日志级别设置
- 确认 `stdout: true` 已设置
- 检查日志文件权限

### 3. 端口被占用

- 修改配置文件中的端口号
- 或者关闭占用端口的程序

### 4. WebSocket 连接失败

- 检查服务器是否启动
- 检查防火墙设置
- 查看服务器日志中的错误信息

## 性能分析

### 使用 pprof

```bash
# 启动程序时添加 pprof
go run . -pprof

# 访问性能分析页面
# http://localhost:8000/debug/pprof/
```

### 使用 Go 工具链

```bash
# CPU 性能分析
go tool pprof http://localhost:8000/debug/pprof/profile

# 内存分析
go tool pprof http://localhost:8000/debug/pprof/heap
```

## 参考资料

- [GoFrame 文档](https://goframe.org/)
- [VS Code Go 调试文档](https://github.com/golang/vscode-go/wiki/debugging)
- [Delve 调试器文档](https://github.com/go-delve/delve)

