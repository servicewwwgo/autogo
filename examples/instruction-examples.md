# 指令类型使用示例

本文档说明如何在 API 请求中使用多种指令类型。

## 支持的指令类型

- `navigate` - 导航指令
- `executeScript` - 执行脚本指令
- `findElement` - 查找元素指令
- `input` - 输入指令
- `keyboard` - 键盘指令
- `mouse` - 鼠标指令
- `getAttribute` - 获取属性指令
- `setAttribute` - 设置属性指令
- `screenshot` - 截图指令

## 基础指令字段

所有指令都包含以下基础字段：

```json
{
  "instructionID": "inst-001",    // 指令ID（必填）
  "tabId": 1,                      // 标签页ID（必填）
  "type": "navigate",              // 指令类型（必填）
  "delay": 1000,                   // 延迟时间（毫秒，可选）
  "retry": 3,                      // 重试次数（可选）
  "timeout": 30000,                // 超时时间（毫秒，可选）
  "ignoreError": false,            // 是否忽略错误（可选）
  "created_at": 1704067200000      // 创建时间戳（必填）
}
```

## 指令示例

### 1. 导航指令 (navigate)

```json
{
  "instructionID": "inst-001",
  "tabId": 1,
  "type": "navigate",
  "delay": 0,
  "retry": 0,
  "timeout": 30000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "url": "https://example.com"
}
```

### 2. 执行脚本指令 (executeScript)

```json
{
  "instructionID": "inst-002",
  "tabId": 1,
  "type": "executeScript",
  "delay": 0,
  "retry": 0,
  "timeout": 30000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "expression": "document.querySelector('#button').click()",
  "awaitPromise": true,
  "returnByValue": true
}
```

### 3. 查找元素指令 (findElement)

```json
{
  "instructionID": "inst-003",
  "tabId": 1,
  "type": "findElement",
  "delay": 0,
  "retry": 3,
  "timeout": 10000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "elementData": {
    "tabId": 1,
    "name": "登录按钮",
    "description": "页面上的登录按钮",
    "selector": "#login-button",
    "selectorType": "css"
  }
}
```

### 4. 输入指令 (input)

```json
{
  "instructionID": "inst-004",
  "tabId": 1,
  "type": "input",
  "delay": 500,
  "retry": 0,
  "timeout": 10000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "elementName": "用户名输入框",
  "text": "testuser",
  "clear": true
}
```

### 5. 键盘指令 (keyboard)

```json
{
  "instructionID": "inst-005",
  "tabId": 1,
  "type": "keyboard",
  "delay": 0,
  "retry": 0,
  "timeout": 5000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "elementName": "搜索框",
  "action": "press",
  "key": "Enter"
}
```

### 6. 鼠标指令 (mouse)

```json
{
  "instructionID": "inst-006",
  "tabId": 1,
  "type": "mouse",
  "delay": 0,
  "retry": 0,
  "timeout": 5000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "elementName": "提交按钮",
  "action": "click",
  "simulate": "true"
}
```

### 7. 获取属性指令 (getAttribute)

```json
{
  "instructionID": "inst-007",
  "tabId": 1,
  "type": "getAttribute",
  "delay": 0,
  "retry": 0,
  "timeout": 5000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "elementName": "链接元素",
  "attribute": "href",
  "usage": "value"
}
```

### 8. 设置属性指令 (setAttribute)

```json
{
  "instructionID": "inst-008",
  "tabId": 1,
  "type": "setAttribute",
  "delay": 0,
  "retry": 0,
  "timeout": 5000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "elementName": "输入框",
  "attribute": "value",
  "value": "新值"
}
```

### 9. 截图指令 (screenshot)

```json
{
  "instructionID": "inst-009",
  "tabId": 1,
  "type": "screenshot",
  "delay": 0,
  "retry": 0,
  "timeout": 10000,
  "ignoreError": false,
  "created_at": 1704067200000,
  "elementName": "页面内容",
  "format": "png",
  "quality": 90,
  "fullPage": true
}
```

## API 请求示例

### 使用 curl

```bash
curl -X POST http://localhost:8000/api/instruction/node-001/1 \
  -H "Content-Type: application/json" \
  -d '{
    "instructions": [
      {
        "instructionID": "inst-001",
        "tabId": 1,
        "type": "navigate",
        "delay": 0,
        "retry": 0,
        "timeout": 30000,
        "ignoreError": false,
        "created_at": 1704067200000,
        "url": "https://example.com"
      },
      {
        "instructionID": "inst-002",
        "tabId": 1,
        "type": "findElement",
        "delay": 1000,
        "retry": 3,
        "timeout": 10000,
        "ignoreError": false,
        "created_at": 1704067201000,
        "elementData": {
          "tabId": 1,
          "name": "登录按钮",
          "description": "页面上的登录按钮",
          "selector": "#login-button",
          "selectorType": "css"
        }
      },
      {
        "instructionID": "inst-003",
        "tabId": 1,
        "type": "mouse",
        "delay": 500,
        "retry": 0,
        "timeout": 5000,
        "ignoreError": false,
        "created_at": 1704067202000,
        "action": "click",
        "simulate": "true"
      }
    ]
  }'
```

### 使用 JavaScript (fetch)

```javascript
const response = await fetch('http://localhost:8000/api/instruction/node-001/1', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    instructions: [
      {
        instructionID: 'inst-001',
        tabId: 1,
        type: 'navigate',
        delay: 0,
        retry: 0,
        timeout: 30000,
        ignoreError: false,
        created_at: Date.now(),
        url: 'https://example.com'
      },
      {
        instructionID: 'inst-002',
        tabId: 1,
        type: 'input',
        delay: 500,
        retry: 0,
        timeout: 10000,
        ignoreError: false,
        created_at: Date.now(),
        elementName: '用户名输入框',
        text: 'testuser',
        clear: true
      }
    ]
  })
});

const result = await response.json();
console.log(result);
```

## 注意事项

1. **指令顺序**: 指令按照数组顺序执行
2. **延迟时间**: `delay` 字段表示执行前的延迟（毫秒）
3. **重试机制**: `retry` 字段表示失败后的重试次数
4. **超时处理**: `timeout` 字段表示指令执行的超时时间（毫秒）
5. **错误处理**: `ignoreError` 为 true 时，即使执行失败也会继续执行下一个指令
6. **时间戳**: `created_at` 字段使用 Unix 时间戳（毫秒）

## 响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "tabId": 1,
    "results": [
      {
        "tabId": "1",
        "instructionID": "inst-001",
        "success": true,
        "error": "",
        "duration": 150,
        "data": {}
      },
      {
        "tabId": "1",
        "instructionID": "inst-002",
        "success": true,
        "error": "",
        "duration": 200,
        "data": {
          "elementId": "elem-123"
        }
      }
    ]
  }
}
```

