# 项目结构说明 📁

## 📂 目录结构

```
go-thread/
├── README.md                    # 项目总览和快速开始
├── CHEATSHEET.md               # 速查手册（面试必备）
├── EXERCISES.md                # 进阶练习题库
├── VISUAL_GUIDE.md             # 可视化学习指南
├── PROJECT_STRUCTURE.md        # 本文件
├── go.mod                      # Go 模块定义
│
├── 01_singleton/               # 单例模式
│   └── main.go                 # ✅ 三种实现：DCL、饿汉、sync.Once
│
├── 02_producer_consumer/       # 生产者-消费者
│   └── main.go                 # ✅ Channel 和 Cond 两种实现
│
├── 03_print_abc/               # 交替打印 ABC
│   └── main.go                 # ✅ 四种方案完整对比
│
├── 04_deadlock/                # 死锁演示与预防
│   └── main.go                 # ✅ 死锁场景 + 五种解决方案
│
└── 05_concurrent_tasks/        # 并发任务控制
    └── main.go                 # ✅ 五种并发控制模式
```

---

## 📖 文档说明

### 1. README.md - 项目总览
**适合人群**：第一次接触本项目的人

**内容**：
- 项目介绍和学习路径
- 5 道经典题目列表
- 快速运行指南
- 核心知识点速查表

**阅读时间**：5 分钟

---

### 2. CHEATSHEET.md - 速查手册 ⭐⭐⭐
**适合人群**：面试前快速复习

**内容**：
- Goroutine vs Thread 对比
- 并发原语速查表
- 5 大题型核心代码
- 常用模板和口诀
- 10 大常见陷阱
- 面试回答模板

**阅读时间**：20 分钟  
**建议**：打印出来随身携带！

---

### 3. EXERCISES.md - 进阶练习题库
**适合人群**：刷题和深入学习

**内容**：
- 初级练习（10 题）
- 中级练习（10 题）
- 高级练习（5 题）
- 变种题目（15 题）
- 实战项目（3 个）
- 测试用例模板

**学习时间**：2-3 周  
**建议**：按顺序完成，不要跳跃

---

### 4. VISUAL_GUIDE.md - 可视化指南
**适合人群**：视觉学习者

**内容**：
- GPM 模型图解
- Channel 工作原理
- 状态机图
- 流程图和时序图
- 决策树
- 记忆口诀

**阅读时间**：30 分钟  
**建议**：配合代码一起看

---

### 5. PROJECT_STRUCTURE.md - 项目结构（本文件）
**适合人群**：想了解项目组织的人

---

## 🎯 5 道经典题详解

### 题目 1：单例模式 (01_singleton/main.go)

**文件大小**：约 200 行  
**运行时间**：< 1 秒

**包含方案**：
1. ✅ 双重检查锁（DCL + atomic）
2. ✅ 饿汉式（包初始化）
3. ⭐ sync.Once（推荐）
4. ❌ 错误示范（简单懒汉）

**关键代码**：
```go
var (
    instance *Singleton
    once     sync.Once
)

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

**学习重点**：
- sync.Once 的使用
- atomic 包的作用
- 并发安全性测试

**面试考点**：
- 为什么推荐 sync.Once？
- Go 如何实现 volatile 效果？
- 双重检查锁的原理？

---

### 题目 2：生产者-消费者 (02_producer_consumer/main.go)

**文件大小**：约 250 行  
**运行时间**：约 3 秒

**包含方案**：
1. ⭐ Channel 实现（推荐）
2. ✅ Mutex + Cond 实现

**关键代码**：
```go
// 方案1：Channel
buffer := make(chan int, 5)
buffer <- value  // 满了自动阻塞
value := <-buffer  // 空了自动阻塞

// 方案2：Cond
for len(buffer) >= capacity {
    cond.Wait()  // 必须用 for！
}
```

**学习重点**：
- Channel 的阻塞特性
- 为什么必须用 for 而不是 if
- Signal vs Broadcast 的区别

**面试考点**：
- Channel 和 Mutex 如何选择？
- 虚假唤醒是什么？
- 如何避免死锁？

---

### 题目 3：交替打印 ABC (03_print_abc/main.go)

**文件大小**：约 300 行  
**运行时间**：约 2 秒

**包含方案**：
1. ⭐ Channel 实现（最简洁）
2. ✅ Sync.Cond 实现
3. ✅ Semaphore 实现
4. ⚠️ Atomic 实现（不推荐）

**关键代码**：
```go
// 信号传递闭环
chA := make(chan struct{})
chB := make(chan struct{})
chC := make(chan struct{})

// A → B → C → A （形成闭环）
```

**学习重点**：
- 如何用 channel 实现顺序控制
- 闭环的重要性
- 初始信号的给法

**面试考点**：
- 如何扩展到 N 个线程？
- 最后一轮为什么不发信号？
- 如果忘记形成闭环会怎样？

---

### 题目 4：死锁演示 (04_deadlock/main.go)

**文件大小**：约 350 行  
**运行时间**：约 5 秒（含超时检测）

**包含场景**：
1. ❌ 嵌套锁死锁演示
2. ✅ 按序加锁解决
3. ✅ 超时机制（TryLock）
4. ✅ 哲学家就餐问题
5. ✅ 转账死锁预防

**关键代码**：
```go
// 按 ID 排序加锁
first, second := mu1, mu2
if from.id > to.id {
    first, second = mu2, mu1
}
first.Lock()
second.Lock()
```

**学习重点**：
- 死锁的四个必要条件
- 如何破坏循环等待
- TryLock 的实现思路

**面试考点**：
- 如何预防死锁？
- 哲学家就餐有几种解法？
- Go 如何检测死锁？

---

### 题目 5：并发任务控制 (05_concurrent_tasks/main.go)

**文件大小**：约 400 行  
**运行时间**：约 10 秒

**包含方案**：
1. ⭐ Worker Pool（任务多）
2. ⭐ Buffered Channel 信号量（任务少）
3. ✅ Semaphore 结构体
4. ✅ 动态限流器
5. ✅ 带超时控制

**关键代码**：
```go
// 方案1：Worker Pool
pool := NewWorkerPool(k)
pool.Start()  // 启动 k 个 worker
pool.Submit(task)

// 方案2：Semaphore
sem := make(chan struct{}, k)
sem <- struct{}{}  // 获取
<-sem              // 释放
```

**学习重点**：
- Worker Pool 的工作原理
- 信号量的实现方式
- 如何选择合适的方案

**面试考点**：
- Worker Pool vs 信号量的区别？
- 如何动态调整并发数？
- 如何防止 goroutine 泄漏？

---

## 🚀 快速开始

### Step 1：克隆/下载项目
```bash
# 你已经在项目目录了
cd /data/workspace/go-thread
```

### Step 2：阅读文档（按顺序）
1. README.md（5 分钟）
2. CHEATSHEET.md（20 分钟）
3. VISUAL_GUIDE.md（30 分钟）

### Step 3：运行代码
```bash
# 按顺序运行 5 道题
go run 01_singleton/main.go
go run 02_producer_consumer/main.go
go run 03_print_abc/main.go
go run 04_deadlock/main.go
go run 05_concurrent_tasks/main.go
```

### Step 4：自己实现一遍
```bash
# 创建练习目录
mkdir my_practice
cd my_practice

# 不看答案，自己写
vim my_singleton.go
go run my_singleton.go
```

### Step 5：做进阶练习
参考 `EXERCISES.md` 完成变种题目

---

## 📊 学习路径推荐

### 🟢 初学者（0-1 周）
```
Day 1-2: 阅读 README + CHEATSHEET
Day 3-4: 运行所有代码，理解输出
Day 5-6: 手写单例和交替打印
Day 7:   总结笔记，画图理解
```

**目标**：能独立写出 5 道题的基础版本

---

### 🟡 进阶者（1-2 周）
```
Week 1: 完成 EXERCISES.md 的初级题
Week 2: 完成中级题，尝试变种
```

**目标**：能快速识别题型并选择最优方案

---

### 🔴 高级者（2-4 周）
```
Week 1-2: 完成高级练习题
Week 3:   完成 1-2 个实战项目
Week 4:   阅读开源项目并发代码
```

**目标**：能设计复杂的并发系统

---

## 🎓 评估标准

### Level 1：初级（60 分）
- [ ] 能独立写出 5 道题的代码
- [ ] 理解每种方案的基本原理
- [ ] 能运行代码并观察输出

### Level 2：中级（75 分）
- [ ] 能口头解释每种方案的优缺点
- [ ] 能完成至少 5 个变种题
- [ ] 能指出常见陷阱

### Level 3：高级（85 分）
- [ ] 能根据场景选择最优方案
- [ ] 能完成 1 个实战项目
- [ ] 能优化性能和解决复杂问题

### Level 4：专家（95 分）
- [ ] 能设计新的并发模式
- [ ] 能阅读和改进开源项目
- [ ] 能指导他人学习

---

## 🔍 代码规范

### 注释风格
```go
/*
════════════════════════════════════════════════════════════════
	题目：[题目名称]
════════════════════════════════════════════════════════════════

🎯 核心思路：...
📚 实现方式：...
⚠️ 关键点：...
*/
```

### 方案标记
- ⭐ - 推荐方案
- ✅ - 可行方案
- ⚠️ - 有缺陷但能运行
- ❌ - 错误示范

### 输出格式
- 🚀 - 任务开始
- ✅ - 任务完成
- ⏸️ - 等待/阻塞
- ❌ - 错误/失败
- 📊 - 统计信息
- ⚙️ - Worker 信息

---

## 🐛 常见问题

### Q1：代码运行报错怎么办？
```bash
# 检查 Go 版本（需要 1.16+）
go version

# 清理缓存
go clean -cache

# 重新运行
go run xxx/main.go
```

### Q2：死锁程序卡住怎么办？
第 4 题会演示真实死锁，等待 2 秒超时即可。  
如需强制退出：`Ctrl + C`

### Q3：如何调试并发代码？
```bash
# 开启 race 检测
go run -race main.go

# 查看 goroutine 数量
runtime.NumGoroutine()

# 打印堆栈
runtime.Stack(buf, true)
```

### Q4：如何测试并发正确性？
参考 `EXERCISES.md` 中的测试用例模板

---

## 📚 扩展资源

### 官方文档
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Memory Model](https://go.dev/ref/mem)
- [sync 包文档](https://pkg.go.dev/sync)

### 推荐阅读
- 《Go 并发编程实战》（第 2 版）
- 《Go 语言高级编程》
- *Concurrency in Go* by Katherine Cox-Buday

### 视频教程
- [Go 并发编程](https://www.youtube.com/results?search_query=golang+concurrency)
- [GopherCon 大会视频](https://www.youtube.com/c/GopherAcademy)

### 开源项目
- [Go 标准库源码](https://github.com/golang/go/tree/master/src)
- [etcd](https://github.com/etcd-io/etcd)
- [Docker](https://github.com/docker/docker)

---

## 🤝 贡献指南

如果你发现问题或有改进建议：

1. **代码错误**：提交 Issue 或 PR
2. **文档改进**：欢迎补充案例
3. **新题目**：可以添加到 EXERCISES.md

---

## 📄 许可证

MIT License - 自由使用和分享

---

## 🎉 祝你学习顺利！

记住：
- 📖 理解原理比记代码重要
- ✍️ 多动手写比看懂更重要
- 🗣️ 能讲清楚比会写更重要

**加油！完全掌握这 5 道题，你就能 cover 90% 的并发语法面试题！**

---

最后更新：2026-01-05  
版本：v1.0
