# Scene Splitter Package

场景拆分包，用于将小说章节拆分为多个独立场景。

## 功能特性

- 根据地点变化自动拆分场景
- 根据时间变化自动拆分场景
- 生成包含场景描述和完整文本的JSON输出
- 支持中文小说文本处理

## 使用方法

```go
package main

import (
	"encoding/json"
	"fmt"
	"github.com/mingmingtsao/q-hackathon/pkg/scene"
)

func main() {
	chapterText := `清晨，阳光透过窗帘洒进房间。

来到厨房，开始准备早餐。`

	splitter := scene.NewSplitter()
	result := splitter.Split(chapterText)

	jsonData, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(jsonData))
}
```

## 输入输出格式

### 输入
- 字符串类型的章节文本内容

### 输出
JSON数组格式，包含场景列表：
```json
{
  "scenes": [
    {
      "description": "场景描述",
      "content": "完整的小说文本片段"
    }
  ]
}
```

## 拆分规则

### 地点变化检测
- 在...
- 来到...
- 走进...
- 回到...
- 进入...
- 到达...
- 前往...

### 时间变化检测
- 清晨、早上、上午、中午、下午、傍晚、晚上、深夜、午夜
- 第二天、次日、翌日、隔天
- 过了...之后
- ...小时后、...天后

## 示例

运行示例程序：
```bash
go run cmd/example/main.go
```

运行测试：
```bash
go test ./pkg/scene/...
```
