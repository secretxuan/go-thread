package main

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"
)

/*
════════════════════════════════════════════════════════════════
	题目：控制最大并发数 k
════════════════════════════════════════════════════════════════

🎯 核心思路：
	有一堆任务，要求每次同时执行 k 个，同一时刻只能有 k 个 goroutine 运行

📚 Go 实现方式：
	1. Worker Pool 模式（推荐 ⭐）
	2. Buffered Channel 作为信号量
	3. Semaphore（golang.org/x/sync）
	4. WaitGroup + Channel 组合

⚠️ 关键点：
	- 控制并发数，不是限制总 goroutine 数
	- 任务完成后要释放资源
	- 避免死锁和泄漏
*/

// 任务定义
type Task struct {
	ID   int
	Data string
}

func (t Task) Execute() {
	duration := time.Duration(rand.Intn(500)+500) * time.Millisecond
	fmt.Printf("🚀 任务 %d 开始执行 [耗时 %v]\n", t.ID, duration)
	time.Sleep(duration)
	fmt.Printf("✅ 任务 %d 执行完成\n", t.ID)
}

// ============================================================
// 方法一：Worker Pool 模式（推荐 ⭐）
// ============================================================
type WorkerPool struct {
	maxWorkers int
	taskQueue  chan Task
	wg         sync.WaitGroup
}

func NewWorkerPool(maxWorkers int) *WorkerPool {
	return &WorkerPool{
		maxWorkers: maxWorkers,
		taskQueue:  make(chan Task, 100), // 任务队列
	}
}

func (wp *WorkerPool) Start() {
	// 启动固定数量的 worker goroutine
	for i := 1; i <= wp.maxWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()
	fmt.Printf("⚙️  Worker %d 启动\n", id)

	// 不断从队列取任务执行
	for task := range wp.taskQueue {
		fmt.Printf("⚙️  Worker %d 接收任务 %d\n", id, task.ID)
		task.Execute()
	}

	fmt.Printf("⚙️  Worker %d 退出\n", id)
}

func (wp *WorkerPool) Submit(task Task) {
	wp.taskQueue <- task
}

func (wp *WorkerPool) Wait() {
	close(wp.taskQueue) // 关闭队列，worker 会自动退出
	wp.wg.Wait()
}

func testWorkerPool(tasks []Task, maxConcurrent int) {
	fmt.Printf("\n【方法一】Worker Pool 模式（最大并发：%d）\n", maxConcurrent)
	fmt.Println(strings.Repeat("─", 60))

	pool := NewWorkerPool(maxConcurrent)
	pool.Start()

	// 提交所有任务
	for _, task := range tasks {
		pool.Submit(task)
	}

	pool.Wait()
	fmt.Println("✅ Worker Pool 完成所有任务")
}

// ============================================================
// 方法二：Buffered Channel 作为信号量
// ============================================================
func testSemaphore(tasks []Task, maxConcurrent int) {
	fmt.Printf("\n【方法二】Buffered Channel 信号量（最大并发：%d）\n", maxConcurrent)
	fmt.Println(strings.Repeat("─", 60))

	// 创建容量为 k 的 channel 作为信号量
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)

		go func(t Task) {
			defer wg.Done()

			// 获取信号量（P 操作）
			sem <- struct{}{}
			defer func() { <-sem }() // 释放信号量（V 操作）

			t.Execute()
		}(task)
	}

	wg.Wait()
	fmt.Println("✅ 信号量方式完成所有任务")
}

// ============================================================
// 方法三：golang.org/x/sync/semaphore 包
// ============================================================
// 注意：这里用自定义实现代替，避免外部依赖
type Semaphore struct {
	ch chan struct{}
}

func NewSemaphore(maxCount int) *Semaphore {
	return &Semaphore{
		ch: make(chan struct{}, maxCount),
	}
}

func (s *Semaphore) Acquire() {
	s.ch <- struct{}{}
}

func (s *Semaphore) Release() {
	<-s.ch
}

func testSemaphoreStruct(tasks []Task, maxConcurrent int) {
	fmt.Printf("\n【方法三】Semaphore 结构体（最大并发：%d）\n", maxConcurrent)
	fmt.Println(strings.Repeat("─", 60))

	sem := NewSemaphore(maxConcurrent)
	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)

		go func(t Task) {
			defer wg.Done()

			sem.Acquire()
			defer sem.Release()

			t.Execute()
		}(task)
	}

	wg.Wait()
	fmt.Println("✅ Semaphore 结构体完成所有任务")
}

// ============================================================
// 方法四：动态控制并发（带限流）
// ============================================================
type RateLimiter struct {
	maxConcurrent int
	currentCount  int
	mu            sync.Mutex
	cond          *sync.Cond
}

func NewRateLimiter(maxConcurrent int) *RateLimiter {
	rl := &RateLimiter{
		maxConcurrent: maxConcurrent,
		currentCount:  0,
	}
	rl.cond = sync.NewCond(&rl.mu)
	return rl
}

func (rl *RateLimiter) Acquire() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// 等待直到有空闲槽位
	for rl.currentCount >= rl.maxConcurrent {
		fmt.Println("⏸️  并发数已满，等待...")
		rl.cond.Wait()
	}

	rl.currentCount++
	fmt.Printf("📊 当前并发数：%d/%d\n", rl.currentCount, rl.maxConcurrent)
}

func (rl *RateLimiter) Release() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.currentCount--
	fmt.Printf("📊 当前并发数：%d/%d\n", rl.currentCount, rl.maxConcurrent)

	// 通知等待的 goroutine
	rl.cond.Signal()
}

func testRateLimiter(tasks []Task, maxConcurrent int) {
	fmt.Printf("\n【方法四】动态限流器（最大并发：%d）\n", maxConcurrent)
	fmt.Println(strings.Repeat("─", 60))

	limiter := NewRateLimiter(maxConcurrent)
	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)

		go func(t Task) {
			defer wg.Done()

			limiter.Acquire()
			defer limiter.Release()

			t.Execute()
		}(task)
	}

	wg.Wait()
	fmt.Println("✅ 限流器完成所有任务")
}

// ============================================================
// 方法五：带超时的并发控制
// ============================================================
func testWithTimeout(tasks []Task, maxConcurrent int, timeout time.Duration) {
	fmt.Printf("\n【方法五】带超时控制（最大并发：%d，超时：%v）\n", maxConcurrent, timeout)
	fmt.Println(strings.Repeat("─", 60))

	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	var successCount, timeoutCount int
	var mu sync.Mutex

	for _, task := range tasks {
		wg.Add(1)

		go func(t Task) {
			defer wg.Done()

			// 尝试获取信号量（带超时）
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()

				// 执行任务（也带超时）
				done := make(chan struct{})
				go func() {
					t.Execute()
					close(done)
				}()

				select {
				case <-done:
					mu.Lock()
					successCount++
					mu.Unlock()
				case <-time.After(timeout):
					mu.Lock()
					timeoutCount++
					mu.Unlock()
					fmt.Printf("⏰ 任务 %d 执行超时\n", t.ID)
				}

			case <-time.After(timeout):
				mu.Lock()
				timeoutCount++
				mu.Unlock()
				fmt.Printf("⏰ 任务 %d 获取信号量超时\n", t.ID)
			}
		}(task)
	}

	wg.Wait()
	fmt.Printf("✅ 完成：%d 成功，%d 超时\n\n", successCount, timeoutCount)
}

// ============================================================
// 测试代码
// ============================================================
func main() {
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("             并发任务控制器（控制最大并发数 k）")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// 生成测试任务
	tasks := make([]Task, 10)
	for i := 0; i < 10; i++ {
		tasks[i] = Task{
			ID:   i + 1,
			Data: fmt.Sprintf("Data_%d", i+1),
		}
	}

	maxConcurrent := 3

	// 测试各种方法
	testWorkerPool(tasks, maxConcurrent)
	time.Sleep(1 * time.Second)

	testSemaphore(tasks, maxConcurrent)
	time.Sleep(1 * time.Second)

	testSemaphoreStruct(tasks, maxConcurrent)
	time.Sleep(1 * time.Second)

	testRateLimiter(tasks[:5], maxConcurrent) // 用少量任务演示
	time.Sleep(1 * time.Second)

	testWithTimeout(tasks[:5], maxConcurrent, 800*time.Millisecond)

	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("✅ 所有测试完成")
	fmt.Println("═══════════════════════════════════════════════════════════")
}

/*
════════════════════════════════════════════════════════════════
	💡 知识点总结
════════════════════════════════════════════════════════════════

1. 五种方案对比：
   ┌─────────────┬─────────┬─────────┬──────────┬────────┐
   │   方案      │  简洁度 │  性能   │  推荐度  │  场景  │
   ├─────────────┼─────────┼─────────┼──────────┼────────┤
   │ Worker Pool │ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐⭐ │ ⭐⭐⭐⭐⭐ │ 通用   │
   │ Semaphore   │ ⭐⭐⭐⭐⭐ │ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐⭐ │ 简单   │
   │ Struct      │ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐   │ 封装   │
   │ RateLimiter │ ⭐⭐⭐   │ ⭐⭐⭐   │ ⭐⭐⭐    │ 限流   │
   │ WithTimeout │ ⭐⭐⭐   │ ⭐⭐⭐   │ ⭐⭐⭐⭐   │ 超时   │
   └─────────────┴─────────┴─────────┴──────────┴────────┘

2. Worker Pool 的优势：
   ✅ 固定数量的 goroutine，资源可控
   ✅ 复用 goroutine，避免频繁创建销毁
   ✅ 任务队列解耦，生产者消费者模式
   ✅ 适合长时间运行的服务

3. Semaphore 的核心思想：
   // 用 buffered channel 实现信号量
   sem := make(chan struct{}, k)

   // 获取（P 操作）
   sem <- struct{}{}

   // 释放（V 操作）
   <-sem

4. 常见陷阱：
   ❌ 忘记释放信号量 → 泄漏
   ❌ 在 defer 之前 panic → 泄漏
   ❌ 缓冲区大小设置错误 → 死锁
   ❌ 混淆并发数和 goroutine 总数

5. Worker Pool vs 直接用 Semaphore：
   Worker Pool：
   - 固定 k 个 goroutine
   - 适合长时间运行
   - 适合任务数远大于 k

   Semaphore：
   - 每个任务一个 goroutine
   - 适合短时间任务
   - 代码更简洁

6. 如何选择方案？
   - 任务数量少（<100）→ Semaphore
   - 任务数量多 → Worker Pool
   - 需要限流 → RateLimiter
   - 需要超时控制 → WithTimeout
   - 追求简洁 → Semaphore

7. 进阶：如何动态调整并发数？
   type DynamicPool struct {
       currentWorkers int
       minWorkers     int
       maxWorkers     int
       mu             sync.Mutex
   }
   // 根据队列长度动态增减 worker

8. 实际项目中的应用：
   - HTTP 请求并发控制
   - 数据库连接池
   - 文件批量处理
   - 爬虫并发控制
   - API 限流

9. 面试回答模板：
   "控制最大并发数 k，推荐两种方案：
    1. Worker Pool：启动 k 个固定 worker goroutine，
       通过 channel 传递任务，适合长时间运行的服务。
    2. Semaphore：用容量为 k 的 buffered channel 作
       为信号量，每个任务获取信号量后执行，完成后释放。
    选择标准是：任务多用 Worker Pool，任务少用 Semaphore。"

10. 性能优化建议：
    - 合理设置 buffer 大小
    - 避免在持有信号量时阻塞
    - 考虑用 sync.Pool 复用对象
    - 监控 goroutine 数量，防止泄漏

11. 扩展：令牌桶限流
    type TokenBucket struct {
        rate     int           // 每秒生成令牌数
        capacity int           // 桶容量
        tokens   int           // 当前令牌数
        lastTime time.Time
        mu       sync.Mutex
    }
    // 适合 QPS 限流
*/
