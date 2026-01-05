package main

import (
	"fmt"
	"sync"
	"time"
)

/*
════════════════════════════════════════════════════════════════
	题目：三个线程交替打印 ABC
════════════════════════════════════════════════════════════════

🎯 核心思路：
	- 线程 A 打印 A，然后通知线程 B
	- 线程 B 打印 B，然后通知线程 C
	- 线程 C 打印 C，然后通知线程 A
	- 形成闭环：A → B → C → A → ...

📚 Go 实现方式：
	1. Channel（推荐）- 简洁优雅
	2. Sync.Cond - 对应 Java 的方式
	3. Semaphore - 信号量方式

⚠️ 关键点：
	- 确保顺序：用信号传递
	- 避免死锁：形成闭环
*/

// ============================================================
// 方法一：Channel 实现（最简洁，推荐 ⭐）
// ============================================================
func printABC_Channel(rounds int) {
	fmt.Println("\n【方法一】Channel 实现")
	fmt.Println("打印顺序：")

	chA := make(chan struct{})
	chB := make(chan struct{})
	chC := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(3)

	// Goroutine A
	go func() {
		defer wg.Done()
		for i := 0; i < rounds; i++ {
			<-chA // 等待信号
			fmt.Print("A")
			chB <- struct{}{} // 通知 B
		}
	}()

	// Goroutine B
	go func() {
		defer wg.Done()
		for i := 0; i < rounds; i++ {
			<-chB // 等待信号
			fmt.Print("B")
			chC <- struct{}{} // 通知 C
		}
	}()

	// Goroutine C
	go func() {
		defer wg.Done()
		for i := 0; i < rounds; i++ {
			<-chC // 等待信号
			fmt.Print("C")
			if i < rounds-1 {
				chA <- struct{}{} // 通知 A（形成闭环）
			}
		}
	}()

	// 启动：给 A 发送第一个信号
	chA <- struct{}{}

	wg.Wait()
	fmt.Println() // 换行
}

// ============================================================
// 方法二：Sync.Cond 实现（对应 Java 方式）
// ============================================================
type Printer struct {
	mu      sync.Mutex
	cond    *sync.Cond
	current int // 当前应该打印的：0=A, 1=B, 2=C
	rounds  int
}

func NewPrinter(rounds int) *Printer {
	p := &Printer{
		current: 0,
		rounds:  rounds,
	}
	p.cond = sync.NewCond(&p.mu)
	return p
}

func (p *Printer) print(id int, letter string) {
	for i := 0; i < p.rounds; i++ {
		p.mu.Lock()

		// 等待轮到自己
		for p.current != id {
			p.cond.Wait()
		}

		// 打印
		fmt.Print(letter)

		// 切换到下一个
		p.current = (p.current + 1) % 3

		// 唤醒所有等待的 goroutine
		p.cond.Broadcast()

		p.mu.Unlock()
	}
}

func printABC_Cond(rounds int) {
	fmt.Println("\n【方法二】Sync.Cond 实现")
	fmt.Println("打印顺序：")

	printer := NewPrinter(rounds)
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		printer.print(0, "A")
	}()

	go func() {
		defer wg.Done()
		printer.print(1, "B")
	}()

	go func() {
		defer wg.Done()
		printer.print(2, "C")
	}()

	wg.Wait()
	fmt.Println()
}

// ============================================================
// 方法三：Semaphore 模拟（用 buffered channel）
// ============================================================
func printABC_Semaphore(rounds int) {
	fmt.Println("\n【方法三】Semaphore（信号量）实现")
	fmt.Println("打印顺序：")

	// 用 buffered channel 模拟信号量
	semA := make(chan struct{}, 1)
	semB := make(chan struct{}, 1)
	semC := make(chan struct{}, 1)

	var wg sync.WaitGroup
	wg.Add(3)

	// Goroutine A
	go func() {
		defer wg.Done()
		for i := 0; i < rounds; i++ {
			<-semA // P 操作（获取信号）
			fmt.Print("A")
			semB <- struct{}{} // V 操作（释放信号给 B）
		}
	}()

	// Goroutine B
	go func() {
		defer wg.Done()
		for i := 0; i < rounds; i++ {
			<-semB
			fmt.Print("B")
			semC <- struct{}{}
		}
	}()

	// Goroutine C
	go func() {
		defer wg.Done()
		for i := 0; i < rounds; i++ {
			<-semC
			fmt.Print("C")
			if i < rounds-1 {
				semA <- struct{}{} // 形成闭环
			}
		}
	}()

	// 初始信号：给 A
	semA <- struct{}{}

	wg.Wait()
	fmt.Println()
}

// ============================================================
// 方法四：原子变量（简单但效率低）
// ============================================================
func printABC_Atomic(rounds int) {
	fmt.Println("\n【方法四】Atomic 实现（自旋等待）")
	fmt.Println("打印顺序：")

	var current int32 = 0 // 0=A, 1=B, 2=C
	var wg sync.WaitGroup
	wg.Add(3)

	printFunc := func(id int32, letter string) {
		defer wg.Done()
		for i := 0; i < rounds; i++ {
			// 自旋等待轮到自己（⚠️ 性能较差）
			for {
				if current == id {
					fmt.Print(letter)
					current = (current + 1) % 3
					break
				}
				time.Sleep(1 * time.Millisecond) // 避免 CPU 空转
			}
		}
	}

	go printFunc(0, "A")
	go printFunc(1, "B")
	go printFunc(2, "C")

	wg.Wait()
	fmt.Println()
}

// ============================================================
// 测试代码
// ============================================================
func main() {
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("   三个线程交替打印 ABC")
	fmt.Println("═══════════════════════════════════════")

	rounds := 10 // 打印 10 轮

	// 方法一：Channel（推荐）
	printABC_Channel(rounds)

	time.Sleep(500 * time.Millisecond)

	// 方法二：Cond
	printABC_Cond(rounds)

	time.Sleep(500 * time.Millisecond)

	// 方法三：Semaphore
	printABC_Semaphore(rounds)

	time.Sleep(500 * time.Millisecond)

	// 方法四：Atomic（不推荐，仅作演示）
	printABC_Atomic(rounds)

	fmt.Println("\n═══════════════════════════════════════")
	fmt.Println("✅ 所有方法测试完成")
	fmt.Println("═══════════════════════════════════════")
}

/*
════════════════════════════════════════════════════════════════
	💡 知识点总结
════════════════════════════════════════════════════════════════

1. 四种方案对比：
   ┌──────────┬─────────┬─────────┬──────────┐
   │  方案    │  简洁度 │  性能   │  推荐度  │
   ├──────────┼─────────┼─────────┼──────────┤
   │ Channel  │ ⭐⭐⭐⭐⭐ │ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐⭐ │
   │ Cond     │ ⭐⭐⭐   │ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐   │
   │ Semaphore│ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐  │ ⭐⭐⭐⭐   │
   │ Atomic   │ ⭐⭐⭐   │ ⭐⭐     │ ⭐⭐      │
   └──────────┴─────────┴─────────┴──────────┘

2. Channel 方案的核心思想：
   chA → 打印A → chB → 打印B → chC → 打印C → chA
   ↑_______________________________________________|
   形成信号传递的闭环

3. Cond 方案的关键点：
   - 用 current 变量标记当前应该打印谁
   - 不匹配时 Wait() 等待
   - 打印完 Broadcast() 唤醒所有

4. 为什么不推荐 Atomic 自旋？
   - CPU 空转浪费资源
   - 需要加 sleep 避免 100% CPU
   - 不符合 Go 的并发哲学

5. 如何扩展到 N 个线程？
   // N 个 goroutine 交替打印
   channels := make([]chan struct{}, n)
   for i := 0; i < n; i++ {
       channels[i] = make(chan struct{})
   }
   // 每个 goroutine 从 channels[i] 接收
   // 并发送到 channels[(i+1)%n]

6. 面试回答模板：
   "Go 实现交替打印推荐用 channel 传递信号，形成
    A→B→C→A 的闭环。关键是确保初始信号只发给 A，
    最后一轮 C 不要再通知 A。如果要模拟 Java 方式，
    可以用 sync.Cond 配合状态变量，但代码会更复杂。"

7. 常见陷阱：
   ❌ 忘记形成闭环 → 只打印一轮
   ❌ 最后一轮还发信号 → 死锁
   ❌ 初始不给信号 → 全部阻塞
*/
