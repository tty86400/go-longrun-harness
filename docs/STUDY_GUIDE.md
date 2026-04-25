# STUDY GUIDE

这份 guide 的目标不是教你“怎么调用某家模型 API”，而是教你 **long-run harness 为什么要这样设计**。

---

## 一、先把全局图景建立起来

建议先看三张图：

1. `docs/architecture-overview.png`
2. `docs/control-loop.png`
3. `docs/context-memory.png`

然后把它们和源码目录对应起来：

| 图里的概念 | 对应源码 |
|---|---|
| Harness Engine | `internal/harness/engine.go` |
| Actor / Reviewer / Summarizer prompts | `internal/harness/prompts.go` |
| Provider | `internal/provider/` |
| Tools | `internal/tools/` |
| Session | `internal/harness/session.go` |
| State / events | `internal/harness/types.go` |

---

## 二、你真正要学的五个问题

### 1. 为什么不能只靠长上下文？
因为对话历史不是持久工程状态。  
长任务一定会遇到：

- 历史越来越长
- 上下文预算越来越贵
- 重要信息被淹没
- 失败后难以复盘

所以状态必须拆成：

- prompt 里的热状态
- summary 里的温状态
- 磁盘上的冷状态

---

### 2. 为什么要有 Reviewer？
因为 Actor 最容易犯的错，不是不会写，而是：

- 过早动手
- 忘记验证
- 漏需求
- 提前宣布结束
- 在局部最优里绕圈

Reviewer 的作用就是强制“抬头看路”。

---

### 3. 为什么不用原生 function calling 做第一版？
因为你现在要学的是 harness 结构，而不是某家的 API 细节。  
这份代码故意选了更通用的策略：

- 模型输出 JSON
- harness 解析 JSON
- harness 自己调用工具

这样最容易跨模型、最容易 mock、最容易教学。

---

### 4. 为什么 Session 这么重要？
因为没有落盘，就没有真正的 long-run。

真正重要的是这些文件：

- `state.json`
- `transcript.jsonl`
- `artifacts/*.txt`
- `RUN_REPORT.md`

它们让你有：
- 可复盘性
- 可调试性
- 可恢复性
- 可审计性

---

### 5. 为什么 Provider 必须独立？
因为“怎么接模型”迟早会变，但“控制循环怎么运作”不会经常变。  
所以要把：

- Provider 协议差异
- Harness 控制逻辑
- Tool 执行
- State 持久化

分离开。

这就是这份工程最值得学的设计点之一。

---

## 三、推荐阅读顺序

### 第 1 遍：只看骨架
1. `README.md`
2. `docs/01-architecture-overview.md`
3. `docs/02-control-loop-and-memory.md`

这一步只求建立心智模型。

---

### 第 2 遍：看主循环
1. `internal/harness/types.go`
2. `internal/harness/prompts.go`
3. `internal/harness/engine.go`

这一步重点看：
- 一轮怎么跑完
- 何时执行 tool
- 何时 review
- 何时 summarize
- 何时停止

---

### 第 3 遍：看模型适配层
1. `internal/provider/types.go`
2. `internal/provider/openai.go`
3. `internal/provider/generic_json.go`
4. `internal/provider/mock.go`

这一步重点看：
- 为什么要 Provider 接口
- generic_json 是怎么做到“任意 API”接入的
- mock 为什么对学习特别重要

---

### 第 4 遍：看工具系统
1. `internal/tools/registry.go`
2. `internal/tools/files.go`
3. `internal/tools/shell.go`
4. `internal/tools/git.go`
5. `internal/tools/benchmark.go`

这一步重点看：
- 工具目录如何暴露给模型
- 工具执行结果如何回流到下一轮
- 为什么 tool result 要写 artifact

---

### 第 5 遍：看真实运行结果
看这个目录：

- `runs/mock-demo-*/`

尤其是：
- `RUN_REPORT.md`
- `state.json`
- `transcript.jsonl`

这一步会把“源码结构”真正和“动态轨迹”连起来。

---

## 四、最小可验证实验

### 实验 1：跑 mock demo
```bash
go run ./cmd/harness -config examples/config.mock.json -task examples/tasks/mock_hello.md
```

然后看 `runs/` 里的输出。

---

### 实验 2：改 mock script
编辑：
- `examples/mock/hello_script.json`

把它改成：
- 先 `files.list`
- 再 `files.write`
- 再 `files.read`
- 再 `shell.exec` 跑个 `ls -la`
- 最后 done

看看 transcript 会多什么。

---

### 实验 3：加一个新工具
例如加 `git.diff`：

1. 在 `internal/tools/` 新建实现
2. 在 `NewRegistry()` 注册
3. 观察工具目录 JSON 是否变化

这一步最能帮助你理解 tool system 的可扩展性。

---

## 五、从这份教学版继续往上走

你后续可以升级的方向：

### A. Resume / checkpoint
从 `state.json` 恢复继续跑。

### B. 真正的 token budgeting
把字符数近似改成 tokenizer 精确计数。

### C. 原生 tool calling
把 JSON 协议改成 provider-native tool calls。

### D. 更强记忆系统
分层 summary + 文件索引 + 向量检索。

### E. 更安全执行环境
把 shell 从本地进程换成容器沙箱。

---

## 六、这份样例最值得抄走的设计

如果你只记住三件事，我建议记住这三件：

1. **状态必须落盘**
2. **控制循环必须显式**
3. **模型接入必须和 harness 主循环解耦**

把这三件做好，你已经不是在“调用模型”，而是在“搭建 agent 系统”。

