# 01. 架构总览

## 1. 这套 harness 在解决什么问题？

普通“单轮问答式调用”有一个先天问题：

- 模型一次吐出答案；
- 一旦答案有问题，就只能靠下一轮人工纠偏；
- 长任务会被 prompt 历史拖垮；
- 工程状态分散在对话里，无法真正形成“工作流”。

而 long-run harness 的目标是把模型变成一个 **会持续推进任务的执行体**：

- 会先看现场
- 会做下一步计划
- 会调用工具
- 会检查结果
- 会自我审查
- 会把外部状态写到磁盘
- 会在上下文快爆的时候做摘要

这和“直接问模型写一段代码”是两种完全不同的系统设计。

---

## 2. 五个核心模块

### A. Actor
负责“下一步怎么做”。

它不直接跑命令，而是输出一个结构化 JSON：

```json
{
  "situation_assessment": "当前局面判断",
  "updated_plan": ["步骤1", "步骤2"],
  "actions": [
    {
      "tool": "files.read",
      "args": {"path": "README.md"},
      "reason": "先读现状"
    }
  ],
  "done": false,
  "final_answer": ""
}
```

它本质上是 **决策器**。

---

### B. Tools
负责“真正执行”。

例如：

- `files.read`
- `files.write`
- `shell.exec`
- `git.status`
- `benchmark.run`

工具执行完之后，输出再回流给 Actor / Reviewer。

---

### C. Reviewer
负责“自评”和“方向校正”。

它不负责写文件、不负责运行命令，而是负责问：

- 已完成什么？
- 漏了什么？
- 哪些地方有风险？
- 下一步最值钱的动作是什么？

Reviewer 是这类 harness 能长时间推进而不跑偏的关键之一。

---

### D. Summarizer
负责“上下文压缩”。

当轨迹越来越长时，不可能把全历史永久塞回 prompt。  
因此必须有一个专门的压缩器，把：

- 最近几步原始日志
- 当前目标
- 重要结论
- 未完成 TODO
- 关键 benchmark / 错误

压成一个可以继续携带的小摘要。

---

### E. Session
负责“轨迹持久化”。

它会把每一轮的内容写到磁盘，例如：

- `state.json`
- `transcript.jsonl`
- `RUN_REPORT.md`
- `artifacts/*.txt`

这是 long-run harness 和普通聊天机器人最大的不同之一：

**状态不只存在于 prompt 里，而是落在外部文件系统中。**

---

## 3. 一张图看懂关系

请结合下列图片一起看：

- `docs/architecture-overview.png`
- `docs/control-loop.png`
- `docs/context-memory.png`

推荐阅读方式：

1. 先看图中的箭头方向
2. 再对照 `internal/harness/engine.go`
3. 再去看 `internal/provider/` 和 `internal/tools/`

---

## 4. 为什么这里不用“原生 function calling”做第一版？

因为你要学习 harness 设计本身，而不是某家 API 语法。

所以这里刻意选了更通用的做法：

- 模型返回 JSON 文本
- harness 解析 JSON
- harness 自己执行工具
- harness 再把观察结果喂回下一轮

这种方案的好处是：

1. 最容易跨模型
2. 最容易教学
3. 最容易做 mock
4. 最容易替换 provider

等你把这套吃透，再切换到原生 tool calling，会轻松很多。

---

## 5. 推荐你先读哪些源码文件

### 第一批
- `internal/harness/engine.go`
- `internal/harness/prompts.go`
- `internal/tools/registry.go`

### 第二批
- `internal/provider/openai.go`
- `internal/provider/generic_json.go`
- `internal/harness/session.go`

### 第三批
- `internal/config/config.go`
- `cmd/harness/main.go`

你会发现：  
**控制循环、模型接入、工具执行、状态落盘，这四件事在代码里被刻意解耦了。**
