# 📖 快速索引

> **3 秒找到你想要的内容！**

## 🎯 我想...

### 快速开始
- 🚀 [5 分钟快速体验](QUICKSTART.md#第二步快速运行3-分钟) - 立即跑代码
- 📖 [了解项目概况](README.md#✨-项目特色) - 项目介绍
- 🗺️ [选择学习路径](QUICKSTART.md#第四步选择学习路径) - 1天/1周/2周

### 面试突击
- ⚡ [速查手册](CHEATSHEET.md) - 20分钟背完核心知识
- 💬 [面试回答模板](CHEATSHEET.md#🏆-面试应对策略) - 标准答案
- ⚠️ [十大常见陷阱](CHEATSHEET.md#⚠️-十大常见陷阱) - 避坑指南

### 学习理解
- 🎨 [可视化指南](VISUAL_GUIDE.md) - 流程图、状态机、时序图
- 📚 [项目结构说明](PROJECT_STRUCTURE.md) - 详细文档
- 📊 [项目统计](PROJECT_STATS.md) - 代码量、知识点覆盖

### 动手练习
- 💪 [进阶练习题库](EXERCISES.md) - 43个练习题
- 🏗️ [实战项目](EXERCISES.md#🏃-实战项目) - 3个真实项目
- 📝 [测试用例模板](EXERCISES.md#📊-测试用例模板) - 测试正确性

---

## 📂 文件导航

### 主要文档（按阅读顺序）
1. [README.md](README.md) - **从这里开始** ⭐
2. [QUICKSTART.md](QUICKSTART.md) - 快速上手指南
3. [CHEATSHEET.md](CHEATSHEET.md) - 速查手册 ⭐⭐⭐
4. [VISUAL_GUIDE.md](VISUAL_GUIDE.md) - 可视化学习
5. [EXERCISES.md](EXERCISES.md) - 进阶练习

### 参考文档
- [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) - 项目详细说明
- [PROJECT_STATS.md](PROJECT_STATS.md) - 统计信息
- [INDEX.md](INDEX.md) - 本文件

### 代码文件
- [01_singleton/main.go](01_singleton/main.go) - 单例模式
- [02_producer_consumer/main.go](02_producer_consumer/main.go) - 生产者-消费者
- [03_print_abc/main.go](03_print_abc/main.go) - 交替打印ABC
- [04_deadlock/main.go](04_deadlock/main.go) - 死锁演示
- [05_concurrent_tasks/main.go](05_concurrent_tasks/main.go) - 并发控制

### 工具脚本
- [run_all.sh](run_all.sh) - 一键运行所有示例

---

## 🔍 按主题查找

### 并发原语
| 想学习... | 看这里 | 位置 |
|----------|--------|------|
| goroutine | 所有题目 | 01-05/ |
| channel | 生产消费、交替打印 | 02/, 03/ |
| sync.Mutex | 单例、死锁 | 01/, 04/ |
| sync.WaitGroup | 并发控制 | 05/ |
| sync.Once | 单例模式 | 01/ |
| sync.Cond | 生产消费、交替打印 | 02/, 03/ |
| atomic | 单例、交替打印 | 01/, 03/ |

### 并发模式
| 想学习... | 看这里 | 位置 |
|----------|--------|------|
| 单例模式 | 单例模式题 | 01/ |
| 生产消费 | 生产者-消费者题 | 02/ |
| Worker Pool | 并发控制题 | 05/ |
| 信号量 | 交替打印、并发控制 | 03/, 05/ |
| 死锁预防 | 死锁题 | 04/ |
| 限流器 | 并发控制题 | 05/ |

### 面试题型
| 遇到... | 对应题目 | 核心思路 |
|--------|---------|---------|
| "实现单例" | 题目1 | sync.Once |
| "生产者消费者" | 题目2 | buffered channel |
| "交替打印" | 题目3 | channel 信号闭环 |
| "避免死锁" | 题目4 | 按序加锁 |
| "限制并发数" | 题目5 | Worker Pool |
| "N个线程打印" | 题目3变种 | channel 数组 |
| "实现限流器" | 题目5变种 | 令牌桶 |

---

## 📚 按学习阶段查找

### 阶段1：入门（第1天）
```
上午：
├─ README.md（了解项目）
├─ QUICKSTART.md（选择路径）
└─ 运行 01-05/（看输出）

下午：
├─ CHEATSHEET.md（核心知识）
└─ 手写 01、03（最常考）
```

### 阶段2：巩固（第2-7天）
```
每天：
├─ 手写 1-2 道题（不看答案）
├─ VISUAL_GUIDE.md（看图理解）
└─ EXERCISES.md 初级题（2-3题）
```

### 阶段3：提升（第2周）
```
每天：
├─ EXERCISES.md 中级题（2题）
├─ 变种题练习（1-2题）
└─ 阅读开源代码（1小时）
```

### 阶段4：精通（第3-4周）
```
每周：
├─ 高级练习题（2-3题）
├─ 实战项目（1个）
└─ 总结复习（1次）
```

---

## 🎯 按目标查找

### 目标：明天面试
```
⏰ 必看（2小时）：
├─ CHEATSHEET.md（30分钟）
├─ 跑一遍代码（20分钟）
├─ 手写 01、03（60分钟）
└─ 背面试模板（10分钟）
```

### 目标：1周后面试
```
📅 每天计划（2-3小时）：
├─ Day 1: README + CHEATSHEET
├─ Day 2-3: 手写 5 道题
├─ Day 4-5: VISUAL_GUIDE + 变种题
├─ Day 6: EXERCISES 初级题
└─ Day 7: 总结复习
```

### 目标：系统学习
```
📚 2周计划：
├─ Week 1: 基础 5 题 + 初级练习
└─ Week 2: 中级练习 + 实战项目
```

### 目标：成为专家
```
🚀 1月计划：
├─ Week 1-2: 完成所有练习
├─ Week 3: 2个实战项目
└─ Week 4: 阅读开源代码
```

---

## 💡 按问题查找

### "我不知道从哪里开始"
👉 [QUICKSTART.md](QUICKSTART.md#🏃-第二步快速运行3-分钟)

### "我想快速复习"
👉 [CHEATSHEET.md](CHEATSHEET.md)

### "我看不懂代码"
👉 [VISUAL_GUIDE.md](VISUAL_GUIDE.md#🎯-核心概念可视化)

### "我想做练习"
👉 [EXERCISES.md](EXERCISES.md#📝-从易到难的练习顺序)

### "我想看统计数据"
👉 [PROJECT_STATS.md](PROJECT_STATS.md#📈-代码统计)

### "我想了解项目结构"
👉 [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md#📂-目录结构)

---

## 🔧 常用命令

### 运行代码
```bash
# 一键运行所有示例
./run_all.sh

# 单独运行
go run 01_singleton/main.go
go run 02_producer_consumer/main.go
go run 03_print_abc/main.go
go run 04_deadlock/main.go
go run 05_concurrent_tasks/main.go
```

### 查看文档
```bash
# 速查手册（最重要）
cat CHEATSHEET.md

# 快速上手
cat QUICKSTART.md

# 可视化指南
cat VISUAL_GUIDE.md
```

### 调试
```bash
# race 检测
go run -race 01_singleton/main.go

# 查看 goroutine 数
# 在代码中加入：
fmt.Println(runtime.NumGoroutine())

# pprof 性能分析
go test -cpuprofile=cpu.prof
go tool pprof cpu.prof
```

---

## 📊 快速对照表

### 题目 → 关键语法
| 题目 | 核心语法 | 一句话 |
|------|---------|--------|
| 单例 | `sync.Once` | 保证只执行一次 |
| 生产消费 | `buffered chan` | 满了阻塞，空了等待 |
| 交替打印 | `chan struct{}` | A→B→C→A闭环 |
| 死锁 | 按序加锁 | 破坏循环等待 |
| 并发控制 | Worker Pool | 固定数量worker |

### 语法 → 使用场景
| 语法 | 适用场景 | 示例 |
|------|---------|------|
| `sync.Once` | 只执行一次 | 单例初始化 |
| `sync.Mutex` | 互斥访问 | 保护共享变量 |
| `sync.RWMutex` | 读多写少 | 缓存 |
| `sync.WaitGroup` | 等待完成 | 批量任务 |
| `sync.Cond` | 条件等待 | 生产消费 |
| `channel` | 通信同步 | goroutine通信 |
| `atomic` | 原子操作 | 简单计数 |

### 场景 → 推荐方案
| 场景 | 推荐方案 | 理由 |
|------|---------|------|
| 保护共享数据 | Mutex | 简单直接 |
| goroutine通信 | Channel | Go惯用方式 |
| 等待完成 | WaitGroup | 标准做法 |
| 限制并发 | Worker Pool | 资源可控 |
| 读多写少 | RWMutex | 性能好 |

---

## 🎓 学习路线图

```
入门（60分）
    ↓
能跑通代码，理解思路
    ↓
中级（75分）
    ↓
能独立写出5道题
    ↓
高级（85分）
    ↓
能完成变种题，设计系统
    ↓
专家（95分）
    ↓
能改进方案，指导他人
```

**你现在在哪个阶段？选择对应的学习资源！**

---

## 🏆 成就系统

### 🏅 青铜（入门）
- [ ] 跑通所有代码
- [ ] 阅读完 CHEATSHEET
- [ ] 理解 5 道题的思路

### 🥈 白银（熟练）
- [ ] 独立写出 5 道题
- [ ] 完成 10 个练习题
- [ ] 能讲解实现原理

### 🥇 黄金（精通）
- [ ] 完成 20 个练习题
- [ ] 完成 1 个实战项目
- [ ] 能设计并发系统

### 💎 钻石（专家）
- [ ] 完成所有练习题
- [ ] 完成 2 个实战项目
- [ ] 能优化性能

**你的目标是什么段位？**

---

## 📞 寻求帮助

### 遇到问题？按顺序查找：

1. **查看代码注释**
   - 每个文件都有详细注释
   - 包含核心思路和常见陷阱

2. **查看可视化指南**
   - VISUAL_GUIDE.md
   - 有流程图和时序图

3. **查看项目说明**
   - PROJECT_STRUCTURE.md
   - 常见问题解答

4. **查看速查手册**
   - CHEATSHEET.md
   - 有面试回答模板

---

## 🎉 开始学习

**准备好了吗？现在就开始吧！**

```bash
# 第一步：快速体验（5分钟）
./run_all.sh

# 第二步：学习核心（20分钟）
cat CHEATSHEET.md

# 第三步：开始练习（∞）
mkdir my_practice
cd my_practice
vim singleton.go
```

**祝你学习顺利，面试成功！** 🚀

---

<div align="center">

**📖 [返回首页](README.md)**

Made with ❤️ by AI Programming Assistant

</div>
