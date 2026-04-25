# 04. 带你走一遍：一次最小 harness 运行

这里推荐你先跑：

```bash
go run ./cmd/harness -config examples/config.mock.json -task examples/tasks/mock_hello.md
```

这个 demo 不需要真实模型 API。

---

## Step 0：读任务

任务要求：

1. 先查看当前目录
2. 写 `hello.txt`
3. 再读回来验证
4. 最后结束

这其实是一个极小型“计划 → 执行 → 验证 → 完成”的完整闭环。

---

## Step 1：Actor 决定先看目录

Mock provider 的第一条响应大意是：

```json
{
  "updated_plan": ["List the workspace", "Create hello.txt", "Read hello.txt to verify"],
  "actions": [
    {
      "tool": "files.list",
      "args": {"path": ".", "recursive": false},
      "reason": "Confirm the workspace contents."
    }
  ]
}
```

也就是：  
**在做任何写入前，先观察现场。**

这是好的 agent 习惯。

---

## Step 2：Harness 执行 `files.list`

工具被 Registry 路由到 `FilesListTool`。  
执行结果会被写进：

- `transcript.jsonl`
- `artifacts/step-001-action-01-files_list.txt`

这一步非常关键，因为从这一刻起，系统有了 **外部、可复盘的轨迹**。

---

## Step 3：Actor 决定写文件

第二轮，Mock provider 给出：

```json
{
  "actions": [
    {
      "tool": "files.write",
      "args": {
        "path": "hello.txt",
        "content": "This file was created by the Go long-run harness mock demo.\n"
      },
      "reason": "Persist a visible output file."
    }
  ]
}
```

这说明 Actor 在执行“把成果写到磁盘”这件事，而不是把成果只留在回复文字里。

---

## Step 4：Harness 执行 `files.write`

`FilesWriteTool` 会：

1. 校验路径不能逃出 root
2. 自动创建父目录
3. 写入文件
4. 返回执行结果

这一步体现了 harness 的另一个核心思想：

**模型表达意图，系统负责安全且可审计地执行。**

---

## Step 5：Actor 决定读回来验证

第三轮返回：

```json
{
  "actions": [
    {
      "tool": "files.read",
      "args": {"path": "hello.txt"},
      "reason": "Verify the file content was written correctly."
    }
  ]
}
```

这一步非常像真实工程中的：

- 写代码后跑测试
- 改配置后读回文件
- 优化后再跑 benchmark

关键不是“做了”，而是“验证过了”。

---

## Step 6：最终宣布完成

第四轮设置：

```json
{
  "done": true,
  "actions": [],
  "final_answer": "Mock demo complete ..."
}
```

此时 harness 停止循环，并写出 `RUN_REPORT.md`。

---

## 这次 demo 里你应该特别注意的点

### 1. done 不等于“模型说它完成了”
只有 harness 看到：
- `done=true`
- 且当前轮没有再需要动作  
它才会结束。

---

### 2. 文件和日志是第一公民
不是“附属物”。

一个真正能跑长任务的系统，轨迹必须被保存在 prompt 之外。

---

### 3. 计划是显式对象，不是隐式脑补
你可以在 `state.json` 里看到：

- 当前 plan
- 当前 todo
- 当前 recent events

这意味着 harness 不是“记忆靠缘分”。

---

## 建议你怎样对照源码看

### 先看 CLI 入口
`cmd/harness/main.go`

### 再看主循环
`internal/harness/engine.go`

### 再看某个工具
`internal/tools/files.go`

### 最后看 mock provider
`internal/provider/mock.go`

这样你会最容易把“静态代码”和“动态运行过程”对起来。

---

## 练习题

### 练习 1
把 mock script 改成 6 步，而不是 4 步。  
观察 transcript 会多哪些内容？

### 练习 2
给 `examples/workspace-mock` 里先放几个文件，再看 actor 的第一步是否仍然合理。

### 练习 3
打开 reviewer，把 mock provider 再扩一个 reviewer 脚本。  
体验“自评介入之后，状态如何变化”。

这三步做完，你对 harness 的控制流就不会再停留在概念层了。
