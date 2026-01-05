# Go 并发编程速查手册 🚀

## 📋 面试必背核心概念

### 1. Goroutine vs Thread
```
┌─────────────┬──────────────┬───────────────┐
│   特性      │  Goroutine   │    Thread     │
├─────────────┼──────────────┼───────────────┤
│  创建成本   │  2KB 栈      │   1-2MB 栈    │
│  调度       │  用户态      │   内核态      │
│  数量       │  百万级      │   千级        │
│  切换成本   │  纳秒级      │   微秒级      │
└─────────────┴──────────────┴───────────────┘
```

### 2. Channel 类型对比
```go
// 无缓冲 channel（同步）
ch := make(chan int)
ch <- 1  // 阻塞直到有接收者

// 有缓冲 channel（异步）
ch := make(chan int, 10)
ch <- 1  // 缓冲未满时不阻塞

// 只读/只写 channel
func send(ch chan<- int)   // 只写
func recv(ch <-chan int)   // 只读
```

### 3. 并发原语速查表

| 需求 | 推荐方案 | 关键代码 |
|------|---------|---------|
| 等待 goroutine 完成 | `sync.WaitGroup` | `Add(1)`, `Done()`, `Wait()` |
| 互斥访问 | `sync.Mutex` | `Lock()`, `Unlock()` |
| 读写分离 | `sync.RWMutex` | `RLock()`, `RUnlock()` |
| 只执行一次 | `sync.Once` | `once.Do(func)` |
| 条件变量 | `sync.Cond` | `Wait()`, `Signal()`, `Broadcast()` |
| 对象池 | `sync.Pool` | `Get()`, `Put()` |
| 原子操作 | `sync/atomic` | `LoadInt32()`, `StoreInt32()` |

---

## 🎯 5 大经典题型速记

### 题型 1：单例模式
```go
// ⭐ 推荐：sync.Once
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

// 原理：Once.Do 保证函数只执行一次，底层用原子操作
```

**面试回答**：
> Go 实现单例推荐用 `sync.Once`，它内部用原子操作保证函数只执行一次且线程安全。如果要模拟 Java 的 DCL，需要用 `atomic` 包实现类似 `volatile` 的效果。

---

### 题型 2：生产者-消费者
```go
// ⭐ 推荐：Channel
buffer := make(chan int, 5)

// 生产者
buffer <- value

// 消费者
value := <-buffer

// Java 风格：Mutex + Cond
for len(queue) >= capacity {
    cond.Wait()  // 必须用 for 不能用 if！
}
queue = append(queue, value)
cond.Signal()
```

**面试回答**：
> Go 推荐用 buffered channel，写满自动阻塞生产者，读空自动阻塞消费者。如果用 Cond 必须用 `for` 循环检查条件防止虚假唤醒。

---

### 题型 3：交替打印 ABC
```go
// ⭐ 推荐：Channel 传递信号
chA := make(chan struct{})
chB := make(chan struct{})
chC := make(chan struct{})

// A: 等待 chA → 打印 A → 通知 chB
// B: 等待 chB → 打印 B → 通知 chC
// C: 等待 chC → 打印 C → 通知 chA（闭环）

// 启动：chA <- struct{}{}
```

**关键点**：
1. 形成信号传递闭环 A→B→C→A
2. 初始信号只给 A
3. 最后一轮不要再发信号

---

### 题型 4：死锁预防
```go
// ⚠️ 死锁场景
// G1: Lock(mu1) → Lock(mu2)
// G2: Lock(mu2) → Lock(mu1)

// ✅ 解决方案：按固定顺序加锁
first, second := mu1, mu2
if someCondition {
    first, second = mu2, mu1
}
first.Lock()
second.Lock()
```

**死锁四要素**（破坏任一即可）：
1. 互斥
2. 持有并等待
3. 不可抢占
4. 循环等待 ← 最常用：按序加锁

---

### 题型 5：控制最大并发数 k
```go
// ⭐ 方案 1：Worker Pool（任务多）
type WorkerPool struct {
    maxWorkers int
    taskQueue  chan Task
}
// 启动 k 个固定 worker，从 channel 取任务

// ⭐ 方案 2：Semaphore（任务少）
sem := make(chan struct{}, k)
sem <- struct{}{}  // 获取
<-sem              // 释放
```

**选择标准**：
- 任务数 < 100：Semaphore（简洁）
- 任务数 > 100：Worker Pool（高效）
- 需要复用 goroutine：Worker Pool

---

## 🔧 常用代码模板

### 模板 1：启动多个 goroutine 并等待完成
```go
var wg sync.WaitGroup

for i := 0; i < n; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        // 任务逻辑
    }(i)  // ⚠️ 必须传参，不能用闭包捕获
}

wg.Wait()
```

### 模板 2：超时控制
```go
done := make(chan struct{})
go func() {
    // 任务
    close(done)
}()

select {
case <-done:
    fmt.Println("完成")
case <-time.After(5 * time.Second):
    fmt.Println("超时")
}
```

### 模板 3：安全关闭 channel
```go
// ⚠️ 只能由发送方关闭 channel
close(ch)

// 接收方检测关闭
value, ok := <-ch
if !ok {
    // channel 已关闭
}

// 或用 range
for value := range ch {
    // 自动处理关闭
}
```

### 模板 4：TryLock 实现
```go
type TryMutex struct {
    ch chan struct{}
}

func (tm *TryMutex) TryLock(timeout time.Duration) bool {
    select {
    case tm.ch <- struct{}{}:
        return true
    case <-time.After(timeout):
        return false
    }
}
```

### 模板 5：读写锁正确用法
```go
var (
    data   map[string]int
    rwLock sync.RWMutex
)

// 读操作
rwLock.RLock()
value := data[key]
rwLock.RUnlock()

// 写操作
rwLock.Lock()
data[key] = value
rwLock.Unlock()
```

---

## ⚠️ 十大常见陷阱

### 1. 闭包捕获循环变量
```go
// ❌ 错误
for i := 0; i < 10; i++ {
    go func() {
        fmt.Println(i)  // 可能全是 10
    }()
}

// ✅ 正确
for i := 0; i < 10; i++ {
    go func(id int) {
        fmt.Println(id)
    }(i)  // 传参
}
```

### 2. 向已关闭的 channel 发送
```go
close(ch)
ch <- 1  // ❌ panic: send on closed channel
```

### 3. 关闭 nil channel
```go
var ch chan int
close(ch)  // ❌ panic: close of nil channel
```

### 4. 忘记 defer unlock
```go
mu.Lock()
if err != nil {
    return err  // ❌ 忘记解锁
}
mu.Unlock()

// ✅ 正确
mu.Lock()
defer mu.Unlock()
```

### 5. 死锁：向无缓冲 channel 自己发送
```go
ch := make(chan int)
ch <- 1  // ❌ 死锁：没有接收者
```

### 6. WaitGroup 计数器为负
```go
wg.Done()  // ❌ 在 Add 之前调用
wg.Add(1)
```

### 7. 多次关闭同一个 channel
```go
close(ch)
close(ch)  // ❌ panic: close of closed channel
```

### 8. 并发读写 map
```go
// ❌ 不加锁并发读写
m[key] = value  // fatal error: concurrent map writes

// ✅ 用 sync.Map 或加锁
var m sync.Map
m.Store(key, value)
```

### 9. Cond 用 if 而不是 while
```go
// ❌ 错误
if condition {
    cond.Wait()  // 虚假唤醒
}

// ✅ 正确
for condition {
    cond.Wait()
}
```

### 10. Goroutine 泄漏
```go
// ❌ channel 永远不关闭
go func() {
    for value := range ch {  // 永远阻塞
        process(value)
    }
}()

// ✅ 用 context 控制
go func() {
    for {
        select {
        case value := <-ch:
            process(value)
        case <-ctx.Done():
            return
        }
    }
}()
```

---

## 🎓 进阶知识点

### Context 使用场景
```go
// 1. 超时控制
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// 2. 取消信号
ctx, cancel := context.WithCancel(context.Background())
go work(ctx)
cancel()  // 通知所有 goroutine 退出

// 3. 传递值
ctx := context.WithValue(ctx, key, value)
```

### Select 多路复用
```go
select {
case v := <-ch1:
    // 处理 ch1
case v := <-ch2:
    // 处理 ch2
case ch3 <- v:
    // 发送到 ch3
case <-time.After(1 * time.Second):
    // 超时
default:
    // 非阻塞
}
```

### 内存模型关键点
1. **单个 goroutine 内**：顺序一致性
2. **跨 goroutine**：需要同步原语
3. **Happen-Before 规则**：
   - channel 发送 happens-before 接收
   - Unlock happens-before Lock
   - Once.Do 的函数 happens-before Do 返回

---

## 📊 性能优化建议

### 1. 减少锁竞争
```go
// ❌ 粗粒度锁
mu.Lock()
// 大量操作
mu.Unlock()

// ✅ 细粒度锁
// 小量操作
mu.Lock()
criticalSection()
mu.Unlock()
// 继续非临界区操作
```

### 2. 读多写少用 RWMutex
```go
// 10 个读 1 个写 → RWMutex 快 5-10 倍
rwMu.RLock()  // 允许多个并发读
data := m[key]
rwMu.RUnlock()
```

### 3. 避免在热路径创建 goroutine
```go
// ❌ 每次请求创建
for _, item := range items {
    go process(item)
}

// ✅ 用 Worker Pool
pool.Submit(task)
```

### 4. 使用 sync.Pool 复用对象
```go
var bufPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

buf := bufPool.Get().(*bytes.Buffer)
defer bufPool.Put(buf)
```

### 5. 合理设置 channel buffer
```go
// 无缓冲：强同步，性能低
ch := make(chan int)

// 小缓冲：减少阻塞
ch := make(chan int, 10)

// 大缓冲：高吞吐，但占内存
ch := make(chan int, 10000)
```

---

## 🏆 面试应对策略

### 题型识别表
| 关键词 | 对应模式 | 推荐方案 |
|-------|---------|---------|
| "单例"、"只创建一次" | Singleton | sync.Once |
| "生产"、"消费"、"队列" | Producer-Consumer | Channel |
| "交替"、"顺序"、"轮流" | Ordering | Channel 信号 |
| "死锁"、"嵌套锁" | Deadlock | 按序加锁 |
| "限制并发"、"最多k个" | Concurrency Control | Semaphore/Pool |

### 回答模板
1. **说思路**：先说核心思路（1 句话）
2. **列方案**：列举 2-3 种方案
3. **选推荐**：说明推荐方案及原因
4. **讲细节**：关键点、陷阱
5. **提优化**：性能优化建议

### 示例回答（单例模式）
> **思路**：保证只创建一个实例。  
> **方案**：Go 有三种实现：饿汉式（包初始化）、DCL（atomic+双检）、sync.Once。  
> **推荐**：sync.Once，因为代码简洁且底层用原子操作性能好。  
> **细节**：Once.Do 保证函数只执行一次，即使并发调用也只有一个 goroutine 执行，其他会阻塞等待。  
> **陷阱**：如果用 DCL 要注意用 atomic 防止指令重排。

---

## 📚 学习资源

### 官方文档
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Memory Model](https://go.dev/ref/mem)
- [sync 包文档](https://pkg.go.dev/sync)

### 推荐书籍
- 《Go 并发编程实战》
- 《Go 语言高级编程》
- 《Concurrency in Go》

### 在线练习
- [Go by Example - Goroutines](https://gobyexample.com/goroutines)
- [Tour of Go - Concurrency](https://go.dev/tour/concurrency/1)

---

## 🎯 最后建议

### 刷题顺序
1. 先把 5 道经典题全部理解透彻
2. 每道题至少手写 3 遍
3. 尝试变种（如 4 个线程打印 ABCD）
4. 总结套路和模板

### 面试准备
- ✅ 理解原理，不要死记代码
- ✅ 能画图解释（如 channel 的阻塞机制）
- ✅ 准备 2-3 个真实项目中的并发场景
- ✅ 了解 Go 并发模型的优势

### 常见追问
- "为什么用 channel 而不是锁？"
- "如何检测 goroutine 泄漏？"
- "sync.Once 的实现原理？"
- "如何优化高并发场景？"

---

**祝你面试顺利！🎉**
