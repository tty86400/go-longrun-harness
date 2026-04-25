# 02. 控制循环与记忆管理

## 1. 控制循环的真实骨架

`internal/harness/engine.go` 的主循环，逻辑上就是：

```text
for each step:
    1. actor 决定下一步
    2. 执行动作
    3. 记录观察
    4. reviewer 自评（可选）
    5. summarizer 压缩上下文（按条件）
    6. 保存状态
```

它对应的是“软件工程流水线”，不是普通聊天。

---

## 2. 你可以把每一轮理解成一个 commit 周期

一次典型迭代大致是：

1. **读现状**  
   `files.read` / `files.list` / `git.status`

2. **做改动**  
   `files.write` / `files.append` / `shell.exec`

3. **验证改动**  
   `shell.exec` / `benchmark.run`

4. **评价结果**  
   Reviewer 说“还缺什么 / 下一步优先级是什么”

这比“让模型一口气写完整项目”稳得多。

---

## 3. 为什么要保存 `state.json`？

因为 prompt 不是唯一状态源。

`state.json` 里放的是：

- 当前 objective
- 当前 step
- 当前 plan
- 当前 todo
- rolling summary
- recent events
- 是否完成
- final answer

这意味着：

- 程序崩了，日志还在
- 你可以复盘每一步为什么这么做
- 未来可以很自然地做 resume / checkpoint 机制

---

## 4. Recent Events 与 Rolling Summary 的分工

### Recent Events
保留最近几轮的“高保真”内容：

- actor 决策
- tool 执行结果
- review 结果
- summary 结果

它用于回答：“刚刚发生了什么？”

### Rolling Summary
保留长期任务最关键的压缩信息：

- 目标的当前理解
- 已经完成的阶段
- 关键发现
- 仍未完成的事项

它用于回答：“到目前为止最重要的事实是什么？”

---

## 5. 为什么这里用字符数而不是严格 token 数？

因为这是教学版 harness。  
在第一版里，字符数近似足以帮助你理解：

- prompt 会越来越大
- 必须在某个阈值前做摘要
- 只带最近几步原始信息进下一轮

真实生产系统里，你会把这里替换成：

- tokenizer 精确计数
- provider 返回的 usage
- KV cache / prefix cache 策略
- 向量检索或外部记忆系统

---

## 6. 自评为什么不是“可有可无”？

很多新手会以为 Reviewer 只是锦上添花。  
其实不是。

Reviewer 的价值在于，它强制系统做三件事：

1. **停下来反思**  
2. **列出缺口**  
3. **把下一步优先级显式写出来**

这对长任务特别关键，因为模型最容易犯的错不是“不会做”，而是：

- 做了不重要的事
- 反复绕圈
- 提前宣布完成
- 忘了验证

---

## 7. 什么时候触发 Summary？

当前实现里有两种触发：

1. 每 `summarize_every` 步一次
2. prompt 估算字符数超过 `max_prompt_chars`

这是最简单也最易学的版本。  
你后续可以扩展成：

- 超过使用率阈值就 summarize
- 最近 N 步都失败时强制 summarize
- benchmark 前后都强制 summarize
- 每个阶段完成后做 phase summary

---

## 8. 一个很重要的教学点

长程 agent 不是“超长 prompt”问题。  
而是“**状态如何被维护**”的问题。

你可以把状态分成三层：

### 热状态（Hot State）
下一轮一定要带上的：
- objective
- 当前 plan
- 当前 todo
- 最近若干 events

### 温状态（Warm State）
阶段性摘要：
- rolling summary
- 关键错误
- 关键性能结果

### 冷状态（Cold State）
磁盘上的完整轨迹：
- transcript.jsonl
- artifact 文件
- git 历史
- benchmark 日志

真正让系统能跑很久的，不是把冷状态全部塞回 prompt，  
而是 **需要时有办法重新拿回来**。
