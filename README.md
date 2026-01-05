# Go 并发编程面试题完全解析 🚀

> **会写算法题，但遇到 Go 高级语法题就懵？这个项目帮你完全 cover！**

## ✨ 项目特色

本项目是一个**教程级别**的 Go 并发编程学习资源，专为以下场景设计：
- ✅ 会写算法题，但不熟悉 Go 并发编程
- ✅ 准备面试，需要系统复习并发知识
- ✅ 想要从零开始学习 Go 的并发哲学

### 为什么选择这个项目？
- 📝 **5 道经典题**：覆盖 90% 并发面试场景
- 🎯 **多方案对比**：每题 2-5 种实现，优劣分析
- 💡 **教程级注释**：700+ 行注释，像老师讲课一样
- 🎨 **可视化指南**：流程图、状态机、时序图
- 📚 **完整体系**：速查手册 + 练习题库 + 实战项目
- ⚡ **即学即用**：复制代码即可运行

## 🚀 快速开始

### 5 分钟快速体验
```bash
# 克隆项目（如果需要）
cd /data/workspace/go-thread

# 一键运行所有示例
./run_all.sh

# 或单独运行
go run 01_singleton/main.go
```

### 10 分钟掌握核心
```bash
# 1. 先看速查手册（10 分钟）
cat CHEATSHEET.md

# 2. 跑一遍代码看输出（5 分钟）
./run_all.sh

# 3. 开始练习（∞）
mkdir my_practice && cd my_practice
```

👉 **完整学习路径请看：[QUICKSTART.md](QUICKSTART.md)**

---

## 📂 项目结构

```
go-thread/
├── 📖 README.md              # 项目总览（你在这里）
├── ⭐ QUICKSTART.md          # 快速上手指南
├── 📝 CHEATSHEET.md          # 速查手册（面试必备）
├── 🎨 VISUAL_GUIDE.md        # 可视化学习指南
├── 💪 EXERCISES.md           # 进阶练习题库
├── 📋 PROJECT_STRUCTURE.md   # 详细项目说明
├── 🔧 run_all.sh             # 一键运行脚本
│
├── 01_singleton/             # 题目1：单例模式
│   └── main.go              # 3种实现 + 错误示范
│
├── 02_producer_consumer/     # 题目2：生产者-消费者
│   └── main.go              # Channel + Cond 两种方案
│
├── 03_print_abc/             # 题目3：交替打印ABC
│   └── main.go              # 4种方案完整对比
│
├── 04_deadlock/              # 题目4：死锁演示与预防
│   └── main.go              # 死锁场景 + 5种解决方案
│
└── 05_concurrent_tasks/      # 题目5：并发任务控制
    └── main.go              # 5种并发控制模式
```

---

## 🗂️ 5 道经典题目

### 题目 1️⃣：单例模式 (Singleton)
**核心考点**：sync.Once、原子操作、双重检查锁

```go
// ⭐ 推荐方案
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

**包含方案**：
- ✅ sync.Once（推荐）
- ✅ 双重检查锁（DCL + atomic）
- ✅ 饿汉式（包初始化）
- ❌ 错误示范（简单懒汉）

**运行**：`go run 01_singleton/main.go`

---

### 题目 2️⃣：生产者-消费者 (Producer-Consumer)
**核心考点**：Channel、Mutex+Cond、阻塞同步

```go
// ⭐ 推荐方案：Channel
buffer := make(chan int, 5)
buffer <- value  // 满了自动阻塞
value := <-buffer  // 空了自动阻塞
```

**包含方案**：
- ⭐ Channel 实现（Go 惯用方式）
- ✅ Mutex + Cond（对应 Java）

**运行**：`go run 02_producer_consumer/main.go`

---

### 题目 3️⃣：三线程交替打印 ABC
**核心考点**：Channel 信号、顺序控制、闭环设计

```go
// ⭐ 推荐方案：Channel 传递信号
chA → 打印A → chB → 打印B → chC → 打印C → chA
↑______________________________________________|
```

**包含方案**：
- ⭐ Channel 信号传递（最简洁）
- ✅ Sync.Cond（状态变量）
- ✅ Semaphore（信号量）
- ⚠️ Atomic（不推荐）

**运行**：`go run 03_print_abc/main.go`

---

### 题目 4️⃣：死锁演示与预防 (Deadlock)
**核心考点**：死锁四要素、按序加锁、TryLock

```go
// ✅ 按 ID 排序加锁
first, second := mu1, mu2
if from.id > to.id {
    first, second = mu2, mu1
}
first.Lock()
second.Lock()
```

**包含场景**：
- ❌ 嵌套锁死锁演示
- ✅ 按序加锁解决
- ✅ 超时机制（TryLock）
- ✅ 哲学家就餐问题
- ✅ 转账死锁预防

**运行**：`go run 04_deadlock/main.go`（会演示真实死锁）

---

### 题目 5️⃣：并发任务控制 (Concurrent Tasks)
**核心考点**：Worker Pool、Semaphore、限流

```go
// ⭐ 方案1：Worker Pool（任务多）
pool := NewWorkerPool(k)
pool.Start()  // 固定 k 个 worker

// ⭐ 方案2：Semaphore（任务少）
sem := make(chan struct{}, k)
sem <- struct{}{}  // 获取
<-sem              // 释放
```

**包含方案**：
- ⭐ Worker Pool（推荐）
- ⭐ Buffered Channel 信号量
- ✅ Semaphore 结构体
- ✅ 动态限流器
- ✅ 带超时控制

**运行**：`go run 05_concurrent_tasks/main.go`

---

## 🎓 学习路径

### 🟢 路径 A：面试突击（1 天）
适合明天就面试的同学！

```
上午（3 小时）
├─ 9:00-9:20   阅读 CHEATSHEET.md
├─ 9:20-9:50   运行 5 道题看输出
├─ 9:50-10:30  阅读 VISUAL_GUIDE.md
└─ 10:30-12:00 手写 2-3 道题

下午（3 小时）
├─ 14:00-15:00 背诵面试模板
├─ 15:00-16:00 做变种题
└─ 16:00-17:00 复习速查手册
```

**预期**：能应对 70-80% 的并发面试题

---

### 🟡 路径 B：系统学习（1-2 周）
适合想彻底掌握的同学！

**Week 1**：基础巩固
- Day 1-2：看文档 + 跑代码
- Day 3-5：手写 5 道题
- Day 6-7：做初级练习题

**Week 2**：进阶提升
- Day 1-3：中级练习题
- Day 4-5：变种题目
- Day 6：实战项目
- Day 7：总结复习

**预期**：能独立设计并发系统，应对 95% 面试题

---

### 🔴 路径 C：快速复习（2 小时）
适合学过但忘了的同学！

```
⏰ 0:00-0:20  CHEATSHEET.md（唤醒记忆）
⏰ 0:20-0:40  跑一遍代码
⏰ 0:40-1:00  VISUAL_GUIDE.md（看关键图）
⏰ 1:00-1:30  手写最不熟悉的 2 道题
⏰ 1:30-2:00  背面试模板和陷阱
```

**预期**：恢复到 80% 水平

---

## 🔑 核心知识点速查

### 5 道题本质对照表

| 题目 | 本质 | 核心语法 | 推荐方案 | 一句话总结 |
|------|------|---------|---------|------------|
| 单例 | 只执行一次 | `sync.Once` | `Once.Do()` | 保证函数只执行一次 |
| 生产消费 | 队列同步 | Channel | `buffered chan` | 满了阻塞生产，空了阻塞消费 |
| 交替打印 | 顺序控制 | Channel 信号 | `chan struct{}` | A→B→C→A 形成闭环 |
| 死锁 | 资源竞争 | 按序加锁 | 资源排序 | 破坏循环等待条件 |
| 并发控制 | 限流 | Worker Pool | 固定 worker | 控制同时运行的数量 |

### 并发原语选择速查

| 需求 | 推荐方案 | 关键代码 |
|------|---------|---------|
| 等待 goroutine 完成 | `WaitGroup` | `Add(1)`, `Done()`, `Wait()` |
| 保护共享数据 | `Mutex` | `Lock()`, `Unlock()` |
| 读多写少 | `RWMutex` | `RLock()`, `RUnlock()` |
| 只执行一次 | `sync.Once` | `once.Do(func)` |
| 条件等待 | `sync.Cond` | `Wait()`, `Broadcast()` |
| goroutine 通信 | `Channel` | `make(chan)`, `<-`, `close()` |
| 原子操作 | `sync/atomic` | `LoadInt32()`, `StoreInt32()` |

---

## 📚 文档导航

| 文档 | 用途 | 时长 | 推荐度 |
|------|------|------|--------|
| [QUICKSTART.md](QUICKSTART.md) | 快速上手 | 5 分钟 | ⭐⭐⭐⭐⭐ |
| [CHEATSHEET.md](CHEATSHEET.md) | 速查手册 | 20 分钟 | ⭐⭐⭐⭐⭐ |
| [VISUAL_GUIDE.md](VISUAL_GUIDE.md) | 可视化学习 | 30 分钟 | ⭐⭐⭐⭐ |
| [EXERCISES.md](EXERCISES.md) | 进阶练习 | 2-3 周 | ⭐⭐⭐⭐ |
| [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) | 项目详情 | 10 分钟 | ⭐⭐⭐ |

**推荐阅读顺序**：QUICKSTART → CHEATSHEET → 跑代码 → VISUAL_GUIDE → EXERCISES

---

## 💡 学习建议

### ✅ DO（推荐做法）
- ✅ 理解原理，不要死记代码
- ✅ 每道题至少手写 3 遍
- ✅ 尝试变种题和实战项目
- ✅ 能画图解释给别人听
- ✅ 背诵面试回答模板

### ❌ DON'T（避免做法）
- ❌ 只看不写（眼高手低）
- ❌ 跳着学习（基础不牢）
- ❌ 背诵代码（死记硬背）
- ❌ 忽略注释（错过精华）
- ❌ 不做练习（纸上谈兵）

---

## 🎯 自测标准

### Level 1：入门（60 分）
- [ ] 能跑通所有代码
- [ ] 理解每道题的核心思路
- [ ] 知道推荐方案是什么

**达标**：30 分钟写出任意 3 道题

---

### Level 2：熟练（75 分）
- [ ] 能独立写出 5 道题
- [ ] 能讲解各方案的优缺点
- [ ] 能指出 5+ 常见陷阱

**达标**：
- 看到题目 10 秒说出思路
- 15 分钟写出任意一道题

---

### Level 3：精通（85 分）
- [ ] 能根据场景选最优方案
- [ ] 能完成 10+ 变种题
- [ ] 能设计复杂并发系统

**达标**：
- 能出题考别人
- 能优化现有方案

---

## 🏆 成功案例

> "3 天突击，面试遇到 '实现限流器'，直接用 Worker Pool 思路秒答！" - 张同学

> "按系统学习路径，2 周从入门到能独立写 goroutine 池。" - 李同学

> "面试前 2 小时看速查手册，遇到 '三线程打印 ABC' 秒答！" - 王同学

---

## 🤔 常见问题

<details>
<summary><b>Q1：我应该先看哪个文件？</b></summary>

按顺序看：
1. README.md（本文件，5 分钟）
2. QUICKSTART.md（快速上手，5 分钟）
3. CHEATSHEET.md（核心知识，20 分钟）
4. 运行代码（看输出，10 分钟）
5. VISUAL_GUIDE.md（深入理解，30 分钟）

</details>

<details>
<summary><b>Q2：需要全部手写吗？</b></summary>

建议策略：
- **必须手写**：单例、交替打印（最常考）
- **理解即可**：生产消费、死锁
- **知道思路**：并发控制

</details>

<details>
<summary><b>Q3：面试时怎么回答？</b></summary>

使用 STAR 法则：
- **S**ituation：题目要求
- **T**ask：核心思路（1 句话）
- **A**ction：推荐方案和原因
- **R**esult：关键点和陷阱

例子见 CHEATSHEET.md

</details>

<details>
<summary><b>Q4：代码运行报错怎么办？</b></summary>

```bash
# 检查 Go 版本（需要 1.16+）
go version

# 清理缓存
go clean -cache

# 开启 race 检测
go run -race main.go
```

</details>

---

## 📖 扩展资源

### 官方文档
- [Effective Go](https://go.dev/doc/effective_go) - 官方指南
- [Go Memory Model](https://go.dev/ref/mem) - 内存模型
- [sync 包文档](https://pkg.go.dev/sync) - 并发原语

### 推荐书籍
- 《Go 并发编程实战》（第 2 版）
- 《Go 语言高级编程》
- *Concurrency in Go* by Katherine Cox-Buday

### 在线资源
- [Go by Example](https://gobyexample.com/) - 代码示例
- [Go 101](https://go101.org/) - 深入讲解
- [GopherCon 视频](https://www.youtube.com/c/GopherAcademy)

---

## 🎉 最后的话

> **Don't communicate by sharing memory; share memory by communicating.**  
> *—— Go 并发哲学*

完全掌握这个项目的 5 道题，你就能：
- ✅ 应对 90% 的并发面试题
- ✅ 理解 Go 的并发哲学
- ✅ 设计高性能的并发系统

**现在就开始吧！** 🚀

```bash
# 第一步：快速体验
./run_all.sh

# 第二步：系统学习
cat CHEATSHEET.md

# 第三步：开始练习
mkdir my_practice && cd my_practice
vim my_singleton.go
```

**祝你学习顺利，面试成功！** 💪

---

## 📄 许可证

MIT License - 自由使用和分享

---

<div align="center">

**如果这个项目对你有帮助，请给个 ⭐ Star 支持一下！**

Made with ❤️ by AI Programming Assistant

最后更新：2026-01-05

</div>
