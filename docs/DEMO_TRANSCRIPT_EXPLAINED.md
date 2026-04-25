# Demo Transcript Explained

这个文件给你一个“怎么看 transcript.jsonl”的视角。

每条 event 至少会带：

- `timestamp`
- `step`
- `kind`
- `content`
- `tool`（可选）
- `artifact`（可选）

你可以把它理解成“结构化运行审计日志”。

常见 kind：

- `objective`
- `actor_decision`
- `tool_result`
- `review`
- `summary`
- `actor_error`
- `tool_error`
- `noop`

最重要的学习方法不是只看最终答案，而是顺着 transcript 看：

1. 这一轮模型是怎么理解局面的？
2. 它做了什么动作？
3. 动作结果是什么？
4. 下一轮是如何利用这些观察的？

这正是 harness 比单轮 prompt 更值得学习的地方。
