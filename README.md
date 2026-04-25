# Go Long-Run Harness

一个用于学习 **long-horizon / self-review agent harness** 设计的 Go 样例工程。

这套工程不是绑定某一家模型 SDK，而是刻意采用两层抽象：

1. **Provider 适配层**：把“模型 API 接入”从控制循环里拆出去。  
2. **结构化 JSON 动作协议**：让任意模型只要能返回文本 JSON，就能参与工具调用与自评循环。  

因此它既能：
- 接 OpenAI-style Chat Completions 端点；
- 接“任意自定义 JSON API”；
- 用 mock provider 离线演示；
- 继续扩展为 Anthropic / Gemini / MCP / 原生 function-calling 版本。

---

## 你会得到什么

- 可运行的 Go harness 源码
- 任意模型 API 可接入的 provider 设计
- 自评 / 总结 / 上下文裁剪逻辑
- 文件、Shell、Git、Benchmark 工具
- 离线 mock 演示
- 成体系中文学习文档
- 架构图与控制流图

---

## 目录

```text
cmd/harness/                 CLI 入口
internal/config/            配置加载与默认值
internal/provider/          模型 API 适配层
internal/tools/             工具注册与执行
internal/harness/           核心循环、自评、总结、会话落盘
examples/                   示例配置、任务、mock 脚本
docs/                       中文学习文档与架构图
```

---

## 核心思想

这套 harness 的关键不在“让模型一次输出完整答案”，而在于把模型嵌进下面的工程循环：

```text
任务目标
  ↓
生成下一步计划与动作(JSON)
  ↓
执行工具
  ↓
收集观察结果
  ↓
自评 / 修正计划
  ↓
必要时总结 / 裁剪上下文
  ↓
进入下一轮
```

也就是说，模型只负责 **“当前一步最好的下一动作”**，而不是一次性完成整个 8 小时工程。

---

## 快速开始

> 说明：为了让示例工程可以在“纯标准库”条件下直接编译，当前版本使用 **JSON 配置文件**。如果你更偏好 YAML，只需要把 `internal/config/config.go` 的 `json.Unmarshal` 换成 `yaml.v3` 即可，控制循环本身不用改。


### 1) 编译

```bash
go build ./cmd/harness
```

### 2) 运行离线 mock 演示

```bash
go run ./cmd/harness   -config examples/config.mock.json   -task examples/tasks/mock_hello.md
```

运行后会生成一个 `runs/<session-name>-<timestamp>/` 目录，里面有：

- `state.json`
- `transcript.jsonl`
- `RUN_REPORT.md`
- `artifacts/`

### 3) 运行 OpenAI-compatible API

先设置环境变量，例如：

```bash
export OPENAI_API_KEY=your_key_here
```

再运行：

```bash
go run ./cmd/harness   -config examples/config.openai-compatible.json   -task examples/tasks/build_simple_cli.md
```

### 4) 运行本地 vLLM / SGLang / 代理网关

把 `examples/config.local-openai-compatible.json` 里的 `base_url` 改成你的本地端点即可。

---

## 支持的 Provider

### `openai_compatible`

适合几乎所有兼容 `/v1/chat/completions` 的模型网关。

### `generic_json`

适合“不是 OpenAI 协议，但仍然是 JSON 请求/响应”的模型 API。  
你可以通过下面几个字段描述接入方式：

- `endpoint`
- `headers`
- `body`
- `message_field_path`
- `response_text_path`

### `mock`

用于离线学习和测试 harness 控制流。

---

## 重要限制

这是一套 **教学型 harness**，不是生产级安全沙箱：

- `shell.exec` 很强，但**不是隔离环境**
- JSON 结构化输出依赖模型遵守协议
- 上下文预算这里用的是 **字符数近似**，不是严格 token 计数
- `generic_json` 适配器偏通用，复杂协议仍建议写专用 provider

---

## 学习路线

建议按这个顺序看：

1. `docs/01-architecture-overview.md`
2. `docs/02-control-loop-and-memory.md`
3. `docs/03-provider-and-tools.md`
4. `docs/04-guided-walkthrough.md`
5. `docs/05-extension-exercises.md`

---

## 一句话理解这套工程

**Actor 决定下一步，Tools 执行动作，Reviewer 负责自评，Summarizer 负责压缩上下文，Session 负责把轨迹永久落盘。**
