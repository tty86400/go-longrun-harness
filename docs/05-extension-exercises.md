# 05. 扩展路线与练习建议

## 先说结论

你真正应该掌握的，不是“把这个项目跑起来”，  
而是知道 **下一步往哪里扩**。

下面给你一个建议路线。

---

## 第一阶段：把现有结构吃透

目标：
- 看懂一次完整运行
- 理解 actor / reviewer / summarizer / session / tools 的分工
- 能独立改一个 tool

建议练习：

1. 新增 `files.delete` 工具
2. 新增 `git.diff` 工具
3. 给 `RUN_REPORT.md` 增加“关键失败步骤”章节

---

## 第二阶段：把 provider 做强

目标：
- 不只会接 OpenAI-style
- 还能接私有模型 API

建议练习：

1. 为你的目标模型 API 写一个专用 provider
2. 给 `generic_json` 增加更多路径映射能力
3. 让 provider 支持额外 header、tenant、project id 等

到这一步，你就真正具备“任意模型 API 接入”能力了。

---

## 第三阶段：把记忆系统做强

当前版本的 memory 仍然很教学型。  
可以继续加：

1. 精确 token 计数
2. 分层 summary
3. 向量检索
4. 文件级索引
5. benchmark 历史缓存

建议练习：

- 让每次 `benchmark.run` 的结果自动进入一个 `benchmarks.md`
- 让 summary 专门携带“上次性能最好版本的关键指标”

---

## 第四阶段：把自评做强

Reviewer 现在只给高层反馈。  
你还可以继续拆出：

- **Planner**：专门做长期计划
- **Critic**：专门指出问题
- **Executor**：只负责当前一步
- **Summarizer**：只负责压缩上下文

这样就从单智能体，走向“角色分工型 agent system”。

---

## 第五阶段：把执行环境做强

当前 shell tool 并不安全，也不是隔离环境。  
真正要长程跑任务，常见升级路线是：

1. Docker / Firecracker 沙箱
2. 工作目录快照
3. 自动 checkpoint
4. 失败自动回滚
5. 并行试探分支

建议练习：

- 把 `shell.exec` 改为只在 Docker 容器里执行
- 给每个 step 建一个快照目录
- 失败时自动恢复上一个 checkpoint

---

## 第六阶段：切到原生 function calling

等你把现在这套吃透后，再去做：

- OpenAI Responses / Tools
- Anthropic Tool Use
- Gemini Function Calling
- MCP Tool Router

你会明显感觉到：  
这些只是“模型侧协议变化”，而不是 harness 的本质变化。

---

## 最值得做的三个进阶练习

### 练习 A：Resume
让 harness 从已有 `state.json` 恢复继续执行。

### 练习 B：Benchmark-aware reviewer
让 reviewer 在 benchmark 退化时自动阻止继续优化方向。

### 练习 C：多 provider 策略
让 actor 用便宜模型，reviewer 用更强模型，summarizer 用更快模型。

这三个练习做完，你就不只是“会看懂 harness”，而是已经开始具备设计自己的 harness 的能力了。
