# 03. Provider 与 Tools 设计

## 1. 为什么要单独做 Provider 接口？

因为“模型怎么调用”不是控制循环的一部分。

在代码里，Provider 被抽象成：

```go
type Provider interface {
    Name() string
    Generate(ctx context.Context, req ChatRequest) (ChatResponse, error)
}
```

只要实现这个接口，控制循环完全不用关心：

- 你接的是 OpenAI
- 还是本地 vLLM
- 还是某个私有 JSON API
- 还是 mock

这就是最典型的 **依赖倒置**。

---

## 2. 三种 provider 的定位

### `openai_compatible`
适合绝大多数兼容 `/v1/chat/completions` 的服务。

你只需要改：

- `base_url`
- `model`
- `api_key_env`

就能切到很多不同模型。

---

### `generic_json`
适合一些不是 OpenAI 协议的服务，但它们本质上仍是：

- POST 一个 JSON
- 返回一个 JSON

你通过几个路径就能接起来：

- `message_field_path`
- `response_text_path`

这就是“低门槛适配任意 API”的关键。

---

### `mock`
适合学习控制流、写测试、演示 session 落盘。

它最大价值不是“模拟真实模型能力”，  
而是让你在 **没有真实 API 成本** 时，也能看清 harness 每一步在做什么。

---

## 3. 为什么工具系统不直接写死在 engine 里？

因为 engine 只该知道两件事：

1. 有哪些工具可用
2. 给定工具名和参数后，如何执行

因此它只依赖 `Registry`：

- 查询工具目录
- 执行工具
- 把结果记日志

这让你后续很容易加新工具，例如：

- `browser.open`
- `http.request`
- `docker.exec`
- `sql.query`
- `figma.export`

而不用改控制循环主体。

---

## 4. 当前工具有哪些？

### `shell.exec`
执行 Shell 命令。  
最通用，也最危险。这里特别要记住：

**它不是安全隔离层。**

---

### `files.read`
读取文件内容。

### `files.write`
覆盖写文件。

### `files.append`
追加写文件。

### `files.list`
列目录。

---

### `git.status`
获取当前 git 状态。

### `git.commit`
执行 `git add -A && git commit -m`

---

### `benchmark.run`
执行 benchmark 命令。

这在性能优化型任务里非常重要，因为它让模型不只是“改代码”，而是能“对结果负责”。

---

## 5. 结构化 JSON 动作协议的价值

Actor 输出：

```json
{
  "actions": [
    {
      "tool": "shell.exec",
      "args": {
        "command": "go test ./..."
      },
      "reason": "Run tests before changing anything"
    }
  ]
}
```

你会发现这比自然语言可靠得多，因为 harness 可以直接：

- 解析
- 校验
- 执行
- 存档

也因此你很容易做：

- JSON 修复
- schema 版本演进
- 工具调用审计
- 自动回放

---

## 6. 真正要学会的是这条边界

### Provider 解决：
“怎么和模型说话”

### Harness 解决：
“模型一次说完后，系统下一步怎么运行”

### Tools 解决：
“怎么把模型意图落成真实世界动作”

### Session / Memory 解决：
“如何让系统在长任务里不丢状态”

理解这四层分工之后，你基本就抓住 long-run harness 的骨架了。
