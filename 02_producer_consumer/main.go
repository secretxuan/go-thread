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
	题目：生产者-消费者模型
════════════════════════════════════════════════════════════════

🎯 核心思路：
	- 生产者生产数据放入缓冲区
	- 消费者从缓冲区取数据
	- 缓冲区满时生产者等待
	- 缓冲区空时消费者等待

📚 Go 实现方式：
	1. Channel（推荐）- Go 的惯用方式
	2. Mutex + Cond - 对应 Java 的 wait/notify

⚠️ 关键点：
	- while 循环检查条件（不用 if）
	- 操作完要 notify/Broadcast
	- 用 defer 确保解锁
*/

// ============================================================
// 方法一：Channel 实现（Go 惯用方式，推荐 ⭐）
// ============================================================
type ChannelBuffer struct {
	buffer chan int
}

func NewChannelBuffer(capacity int) *ChannelBuffer {
	return &ChannelBuffer{
		buffer: make(chan int, capacity), // 带缓冲的 channel
	}
}

func (cb *ChannelBuffer) Produce(id int, value int) {
	// 写入 channel，满了会自动阻塞
	cb.buffer <- value
	fmt.Printf("✅ 生产者 %d 生产：%d [队列长度: %d/%d]\n",
		id, value, len(cb.buffer), cap(cb.buffer))
}

func (cb *ChannelBuffer) Consume(id int) int {
	// 从 channel 读取，空了会自动阻塞
	value := <-cb.buffer
	fmt.Printf("🔽 消费者 %d 消费：%d [队列长度: %d/%d]\n",
		id, value, len(cb.buffer), cap(cb.buffer))
	return value
}

func (cb *ChannelBuffer) Close() {
	close(cb.buffer)
}

// ============================================================
// 方法二：Mutex + Cond 实现（对应 Java 的 wait/notify）
// ============================================================
type CondBuffer struct {
	buffer   []int
	capacity int
	mu       sync.Mutex
	notEmpty *sync.Cond // 通知：队列非空
	notFull  *sync.Cond // 通知：队列非满
}

func NewCondBuffer(capacity int) *CondBuffer {
	cb := &CondBuffer{
		buffer:   make([]int, 0, capacity),
		capacity: capacity,
	}
	cb.notEmpty = sync.NewCond(&cb.mu)
	cb.notFull = sync.NewCond(&cb.mu)
	return cb
}

func (cb *CondBuffer) Produce(id int, value int) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// ⚠️ 必须用 while 不能用 if！防止虚假唤醒
	for len(cb.buffer) >= cb.capacity {
		fmt.Printf("⏸️  生产者 %d 等待（队列已满）\n", id)
		cb.notFull.Wait() // 等待队列非满
	}

	cb.buffer = append(cb.buffer, value)
	fmt.Printf("✅ 生产者 %d 生产：%d [队列长度: %d/%d]\n",
		id, value, len(cb.buffer), cb.capacity)

	// 通知消费者：队列非空了
	cb.notEmpty.Signal()
}

func (cb *CondBuffer) Consume(id int) int {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// ⚠️ 必须用 while 不能用 if！
	for len(cb.buffer) == 0 {
		fmt.Printf("⏸️  消费者 %d 等待（队列为空）\n", id)
		cb.notEmpty.Wait() // 等待队列非空
	}

	value := cb.buffer[0]
	cb.buffer = cb.buffer[1:]
	fmt.Printf("🔽 消费者 %d 消费：%d [队列长度: %d/%d]\n",
		id, value, len(cb.buffer), cb.capacity)

	// 通知生产者：队列非满了
	cb.notFull.Signal()

	return value
}

// ============================================================
// 测试代码
// ============================================================
func main() {
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("     生产者-消费者模型")
	fmt.Println("═══════════════════════════════════════")

	// 测试 Channel 方式
	fmt.Println("【方法一】Channel 实现（推荐 ⭐）")
	testChannel()

	time.Sleep(2 * time.Second)
	fmt.Println("\n" + strings.Repeat("─", 43) + "\n")

	// 测试 Cond 方式
	fmt.Println("【方法二】Mutex + Cond 实现（对应 Java）")
	testCond()
}

func testChannel() {
	buffer := NewChannelBuffer(5) // 缓冲区大小为 5
	var wg sync.WaitGroup

	// 启动 3 个生产者
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				value := id*100 + j
				buffer.Produce(id, value)
				time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			}
		}(i)
	}

	// 启动 2 个消费者
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				buffer.Consume(id)
				time.Sleep(time.Duration(rand.Intn(150)) * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	buffer.Close()
	fmt.Println("\n✅ Channel 方式测试完成")
}

func testCond() {
	buffer := NewCondBuffer(3) // 缓冲区大小为 3
	var wg sync.WaitGroup

	// 启动 2 个生产者
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				value := id*100 + j
				buffer.Produce(id, value)
				time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			}
		}(i)
	}

	// 启动 2 个消费者
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				buffer.Consume(id)
				time.Sleep(time.Duration(rand.Intn(150)) * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("\n✅ Cond 方式测试完成")
}

/*
════════════════════════════════════════════════════════════════
	💡 知识点总结
════════════════════════════════════════════════════════════════

1. Channel vs Mutex+Cond 对比：
   ┌─────────────┬──────────────┬────────────────┐
   │   特性      │   Channel    │  Mutex+Cond    │
   ├─────────────┼──────────────┼────────────────┤
   │  代码简洁   │   ⭐⭐⭐⭐⭐   │   ⭐⭐⭐        │
   │  性能       │   ⭐⭐⭐⭐     │   ⭐⭐⭐⭐      │
   │  易理解     │   ⭐⭐⭐⭐⭐   │   ⭐⭐⭐        │
   │  Go 惯用    │   是 ✅       │   否           │
   └─────────────┴──────────────┴────────────────┘

2. 为什么必须用 while 不能用 if？
   // ❌ 错误写法
   if len(buffer) == 0 {
       cond.Wait()
   }
   // 醒来后可能又被其他线程抢走了资源

   // ✅ 正确写法
   for len(buffer) == 0 {
       cond.Wait()
   }
   // 醒来后重新检查条件

3. Signal vs Broadcast 的区别：
   - Signal()：唤醒一个等待的 goroutine
   - Broadcast()：唤醒所有等待的 goroutine

4. Channel 的阻塞特性：
   - 写满了自动阻塞生产者
   - 读空了自动阻塞消费者
   - 不需要手动 wait/notify

5. 面试回答模板：
   "Go 实现生产者消费者推荐用 buffered channel，因为
    channel 本身就实现了阻塞和唤醒机制。如果要模拟
    Java 的 wait/notify，可以用 sync.Cond，但要注意
    必须用 for 循环而不是 if 来检查条件，防止虚假唤醒。"
*/
