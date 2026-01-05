# 并发编程进阶练习题 💪

## 📝 从易到难的练习顺序

### 🟢 初级练习（理解基础）

#### 练习 1.1：启动 10 个 goroutine 打印 ID
```go
// 目标：理解 goroutine 基本用法和闭包陷阱
// 要求：启动 10 个 goroutine，正确打印 0-9
// 陷阱：避免闭包捕获循环变量

var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Println(id)
    }(i)  // 关键：传参
}
wg.Wait()
```

#### 练习 1.2：用 channel 实现简单的发布-订阅
```go
// 目标：理解 channel 的基本用法
// 要求：一个发布者向 channel 发送 5 条消息，
//       两个订阅者并发接收并打印
```

#### 练习 1.3：实现一个计数器（带锁）
```go
// 目标：理解互斥锁的作用
// 要求：10 个 goroutine 并发对计数器 +1000 次
//       最终结果应该是 10000
// 对比：不加锁 vs 加锁的结果
```

---

### 🟡 中级练习（综合应用）

#### 练习 2.1：实现四个线程交替打印 ABCD
```go
// 目标：扩展交替打印问题到 N 个线程
// 要求：输出 ABCDABCDABCD...（10 轮）
// 提示：用 channel 数组或状态变量

// 方案 1：Channel 数组
channels := make([]chan struct{}, 4)
for i := 0; i < 4; i++ {
    channels[i] = make(chan struct{})
}

// 方案 2：状态变量 + Cond
var current int32 = 0
```

#### 练习 2.2：实现读写者优先的读写锁
```go
// 目标：理解读写锁的实现原理
// 要求：
//   - 多个读者可以同时读
//   - 写者互斥
//   - 读者优先 vs 写者优先

type RWLock struct {
    readers int
    writer  bool
    // ... 你的实现
}
```

#### 练习 2.3：实现带超时的生产者-消费者
```go
// 目标：综合运用 channel、select、timeout
// 要求：
//   - 生产者生产超时（500ms）则放弃
//   - 消费者消费超时（500ms）则跳过
//   - 缓冲区大小为 3

// 提示：
select {
case buffer <- value:
    // 成功
case <-time.After(500 * time.Millisecond):
    // 超时
}
```

#### 练习 2.4：实现一个并发安全的 LRU 缓存
```go
// 目标：综合运用多种并发原语
// 要求：
//   - Get(key) 和 Put(key, value)
//   - 线程安全
//   - 达到容量上限时淘汰最久未使用的

type LRUCache struct {
    capacity int
    cache    map[string]*Node
    list     *List
    mu       sync.RWMutex
}
```

---

### 🔴 高级练习（实战场景）

#### 练习 3.1：实现分布式限流器（令牌桶）
```go
// 目标：理解限流算法
// 要求：
//   - 每秒生成 10 个令牌
//   - 桶容量 20
//   - Allow() 方法获取令牌

type TokenBucket struct {
    rate       int       // 每秒生成令牌数
    capacity   int       // 桶容量
    tokens     int       // 当前令牌数
    lastUpdate time.Time
    mu         sync.Mutex
}

func (tb *TokenBucket) Allow() bool {
    tb.mu.Lock()
    defer tb.mu.Unlock()

    // 计算应该补充的令牌数
    now := time.Now()
    elapsed := now.Sub(tb.lastUpdate)
    newTokens := int(elapsed.Seconds() * float64(tb.rate))
    
    // 更新令牌数
    tb.tokens = min(tb.capacity, tb.tokens+newTokens)
    tb.lastUpdate = now

    // 尝试获取令牌
    if tb.tokens > 0 {
        tb.tokens--
        return true
    }
    return false
}
```

#### 练习 3.2：实现动态 Worker Pool
```go
// 目标：根据负载动态调整 worker 数量
// 要求：
//   - 初始 minWorkers 个 worker
//   - 队列积压超过阈值时增加到 maxWorkers
//   - 空闲时缩减回 minWorkers

type DynamicPool struct {
    minWorkers int
    maxWorkers int
    current    int
    taskQueue  chan Task
    // ... 你的实现
}

// 提示：用 goroutine 监控队列长度
go pool.monitor()
```

#### 练习 3.3：实现哲学家就餐的五种解法
```go
// 目标：深入理解死锁预防
// 要求实现以下五种方案：
//   1. 资源排序（按 ID 加锁）
//   2. 限制同时就餐人数（最多 4 个）
//   3. 奇偶方案（奇数先左后右，偶数相反）
//   4. 尝试锁（TryLock）
//   5. Arbitrator（仲裁者模式）
```

#### 练习 3.4：实现并发爬虫
```go
// 目标：综合并发编程实战
// 要求：
//   - 最多 k 个并发请求
//   - URL 去重
//   - 深度限制
//   - 优雅关闭

type Crawler struct {
    maxConcurrent int
    maxDepth      int
    visited       sync.Map
    queue         chan string
    wg            sync.WaitGroup
}

func (c *Crawler) Crawl(url string, depth int) {
    // 你的实现
}
```

---

## 🎯 变种题目库

### 单例模式变种

#### 变种 1：懒加载 + 配置参数
```go
// 要求：第一次调用时传入配置，后续调用使用同一配置
func GetInstance(config Config) *Singleton {
    // 只第一次使用 config
}
```

#### 变种 2：支持多种实例类型
```go
// 要求：根据类型返回不同的单例
type InstanceType int

const (
    TypeA InstanceType = iota
    TypeB
)

func GetInstance(t InstanceType) interface{} {
    // 每种类型一个单例
}
```

### 生产者-消费者变种

#### 变种 1：多生产者多消费者（带优先级）
```go
// 要求：高优先级任务优先被消费
type PriorityTask struct {
    Priority int
    Data     interface{}
}

type PriorityQueue struct {
    high   chan PriorityTask
    normal chan PriorityTask
    low    chan PriorityTask
}
```

#### 变种 2：带批量处理的消费者
```go
// 要求：消费者每次最多取 N 个任务批量处理
func (c *Consumer) ConsumeBatch(maxBatch int) []Task {
    batch := make([]Task, 0, maxBatch)
    // 从 channel 取多个任务
    return batch
}
```

### 交替打印变种

#### 变种 1：两个线程交替打印奇偶数
```go
// 要求：线程 A 打印 1 3 5 7 9
//       线程 B 打印 2 4 6 8 10
// 输出：1 2 3 4 5 6 7 8 9 10
```

#### 变种 2：三个线程打印斐波那契数列
```go
// 要求：
//   线程 A 计算 fib(n)
//   线程 B 计算 fib(n+1)
//   线程 C 打印结果
// 要求顺序执行，不能跳步
```

### 并发控制变种

#### 变种 1：带重试的并发控制
```go
// 要求：任务失败后自动重试（最多 3 次）
type RetryTask struct {
    Task
    MaxRetries int
    RetryDelay time.Duration
}
```

#### 变种 2：带熔断的并发控制
```go
// 要求：错误率超过 50% 时熔断，拒绝新任务
type CircuitBreaker struct {
    failureThreshold float64
    failureCount     int
    totalCount       int
    state            State // Open/Closed/HalfOpen
}
```

---

## 🏃 实战项目

### 项目 1：实现一个 goroutine 池
```go
// 功能要求：
// 1. Submit(task) 提交任务
// 2. SetMaxWorkers(n) 动态调整 worker 数
// 3. Stats() 返回统计信息（运行中、队列中、已完成）
// 4. Shutdown() 优雅关闭

type Pool struct {
    maxWorkers  int
    taskQueue   chan func()
    workerQueue chan chan func()
    quit        chan bool
    stats       Stats
}
```

### 项目 2：实现一个并发文件下载器
```go
// 功能要求：
// 1. 分片并发下载
// 2. 断点续传
// 3. 进度回调
// 4. 速度限制

type Downloader struct {
    url           string
    maxConcurrent int
    chunkSize     int64
}

func (d *Downloader) Download(dst string) error {
    // 你的实现
}
```

### 项目 3：实现一个内存数据库
```go
// 功能要求：
// 1. Set/Get/Delete 操作（并发安全）
// 2. 支持 TTL（过期时间）
// 3. 支持事务（原子操作）
// 4. 定期清理过期数据

type MemDB struct {
    data   sync.Map
    ttl    sync.Map
    mu     sync.RWMutex
}
```

---

## 📊 测试用例模板

### 并发正确性测试
```go
func TestConcurrentSafety(t *testing.T) {
    const goroutines = 100
    const operations = 1000

    var wg sync.WaitGroup
    for i := 0; i < goroutines; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := 0; j < operations; j++ {
                // 并发操作
            }
        }()
    }
    wg.Wait()

    // 验证结果
    if expected != actual {
        t.Errorf("Expected %d, got %d", expected, actual)
    }
}
```

### 性能基准测试
```go
func BenchmarkWorkerPool(b *testing.B) {
    pool := NewWorkerPool(10)
    pool.Start()
    defer pool.Shutdown()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        pool.Submit(Task{ID: i})
    }
}
```

### 死锁检测测试
```go
func TestNoDeadlock(t *testing.T) {
    done := make(chan bool)
    
    go func() {
        // 可能死锁的代码
        done <- true
    }()

    select {
    case <-done:
        // 成功
    case <-time.After(5 * time.Second):
        t.Fatal("Deadlock detected")
    }
}
```

---

## 🎓 学习建议

### 第 1 周：基础巩固
- [ ] 完成所有初级练习
- [ ] 理解 goroutine、channel、WaitGroup
- [ ] 手写 5 道经典题各 3 遍

### 第 2 周：进阶提升
- [ ] 完成所有中级练习
- [ ] 学习 Context、Select、sync.Map
- [ ] 尝试所有变种题目

### 第 3 周：实战演练
- [ ] 完成所有高级练习
- [ ] 完成 1-2 个实战项目
- [ ] 阅读优秀开源项目的并发代码

### 第 4 周：总结归纳
- [ ] 整理自己的代码模板库
- [ ] 总结常见陷阱和解决方案
- [ ] 模拟面试，练习讲解思路

---

## 🔍 进阶阅读

### 推荐源码阅读
1. **sync.Pool** - 对象池实现
   ```
   src/sync/pool.go
   ```

2. **sync.Once** - 单次执行保证
   ```
   src/sync/once.go
   ```

3. **channel** - channel 底层实现
   ```
   src/runtime/chan.go
   ```

### 经典论文
- *Communicating Sequential Processes* (CSP) - Tony Hoare
- *The Go Memory Model* - Go 官方文档

### 实战项目推荐
- [Go 标准库 net/http](https://github.com/golang/go/tree/master/src/net/http)
- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [etcd](https://github.com/etcd-io/etcd)

---

## 💡 调试技巧

### 1. 检测 race condition
```bash
go run -race main.go
go test -race ./...
```

### 2. 查看 goroutine 数量
```go
fmt.Println("Goroutines:", runtime.NumGoroutine())
```

### 3. 打印 goroutine 栈信息
```go
buf := make([]byte, 1<<16)
n := runtime.Stack(buf, true)
fmt.Println(string(buf[:n]))
```

### 4. pprof 分析
```go
import _ "net/http/pprof"
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
// 访问 http://localhost:6060/debug/pprof/
```

---

## 🏆 评分标准

自我评估（满分 100）：

- [ ] 能独立写出 5 道经典题 (30 分)
- [ ] 理解每种方案的适用场景 (20 分)
- [ ] 能口头解释实现原理 (20 分)
- [ ] 能完成至少 5 个变种题 (15 分)
- [ ] 能指出常见陷阱和优化点 (15 分)

**60 分及格，80 分以上可以应对大部分面试！**

---

加油！掌握这些你就能完全 cover 并发语法题了！🎉
