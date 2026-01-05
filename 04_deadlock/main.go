package main

import (
	"fmt"
	"sync"
	"time"
)

/*
════════════════════════════════════════════════════════════════
	题目：死锁演示与预防
════════════════════════════════════════════════════════════════

🎯 核心思路：
	死锁的四个必要条件（破坏任一即可预防）：
	1. 互斥：资源不能共享
	2. 持有并等待：已持有资源，还要申请新资源
	3. 不可抢占：资源不能被强行剥夺
	4. 循环等待：形成资源申请的环路

📚 经典场景：
	- 哲学家就餐问题
	- 转账死锁
	- 嵌套锁

⚠️ 预防方法：
	- 按固定顺序加锁
	- 超时机制
	- 尝试锁（TryLock）
	- 死锁检测
*/

// ============================================================
// 场景一：经典死锁 - 嵌套锁反向获取
// ============================================================
func demonstrateDeadlock() {
	fmt.Println("\n【场景一】经典死锁 - 嵌套锁反向获取")

	var mu1, mu2 sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	// Goroutine 1: 先锁 mu1，再锁 mu2
	go func() {
		defer wg.Done()
		mu1.Lock()
		fmt.Println("G1: 🔒 获取锁 mu1")
		time.Sleep(100 * time.Millisecond)

		fmt.Println("G1: ⏳ 等待锁 mu2...")
		mu2.Lock() // ❌ 死锁点
		fmt.Println("G1: 🔒 获取锁 mu2")

		mu2.Unlock()
		mu1.Unlock()
	}()

	// Goroutine 2: 先锁 mu2，再锁 mu1
	go func() {
		defer wg.Done()
		mu2.Lock()
		fmt.Println("G2: 🔒 获取锁 mu2")
		time.Sleep(100 * time.Millisecond)

		fmt.Println("G2: ⏳ 等待锁 mu1...")
		mu1.Lock() // ❌ 死锁点
		fmt.Println("G2: 🔒 获取锁 mu1")

		mu1.Unlock()
		mu2.Unlock()
	}()

	// 启动检测 goroutine
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("✅ 完成（不会到达）")
	case <-time.After(2 * time.Second):
		fmt.Println("❌ 检测到死锁！2 秒超时")
	}
}

// ============================================================
// 解决方案一：按固定顺序加锁
// ============================================================
func solveByOrder() {
	fmt.Println("\n【解决方案一】按固定顺序加锁")

	var mu1, mu2 sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	// 定义锁的顺序：总是先 mu1，后 mu2
	lockInOrder := func(name string) {
		defer wg.Done()
		// ✅ 统一顺序
		mu1.Lock()
		fmt.Printf("%s: 🔒 获取锁 mu1\n", name)

		mu2.Lock()
		fmt.Printf("%s: 🔒 获取锁 mu2\n", name)

		fmt.Printf("%s: ✅ 执行业务逻辑\n", name)

		mu2.Unlock()
		mu1.Unlock()
	}

	go lockInOrder("G1")
	go lockInOrder("G2")

	wg.Wait()
	fmt.Println("✅ 成功完成，无死锁")
}

// ============================================================
// 解决方案二：超时机制（用 channel 模拟 TryLock）
// ============================================================
type TryMutex struct {
	ch chan struct{}
}

func NewTryMutex() *TryMutex {
	return &TryMutex{
		ch: make(chan struct{}, 1),
	}
}

func (tm *TryMutex) Lock() {
	tm.ch <- struct{}{}
}

func (tm *TryMutex) Unlock() {
	<-tm.ch
}

func (tm *TryMutex) TryLock(timeout time.Duration) bool {
	select {
	case tm.ch <- struct{}{}:
		return true
	case <-time.After(timeout):
		return false
	}
}

func solveByTimeout() {
	fmt.Println("\n【解决方案二】超时机制（TryLock）")

	mu1 := NewTryMutex()
	mu2 := NewTryMutex()
	var wg sync.WaitGroup
	wg.Add(2)

	tryLockWithTimeout := func(name string, first, second *TryMutex) {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			first.Lock()
			fmt.Printf("%s: 🔒 获取第一把锁\n", name)

			// 尝试获取第二把锁（带超时）
			if second.TryLock(500 * time.Millisecond) {
				fmt.Printf("%s: 🔒 获取第二把锁\n", name)
				fmt.Printf("%s: ✅ 执行业务逻辑\n", name)

				second.Unlock()
				first.Unlock()
				return
			} else {
				// 超时，释放第一把锁，重试
				fmt.Printf("%s: ⏰ 获取第二把锁超时，释放第一把锁，重试...\n", name)
				first.Unlock()
				time.Sleep(time.Duration(i*100) * time.Millisecond) // 退避
			}
		}
		fmt.Printf("%s: ❌ 重试 3 次失败\n", name)
	}

	go tryLockWithTimeout("G1", mu1, mu2)
	go tryLockWithTimeout("G2", mu2, mu1)

	wg.Wait()
	fmt.Println("✅ 完成（可能部分成功）")
}

// ============================================================
// 场景二：哲学家就餐问题
// ============================================================
type Fork struct {
	mu sync.Mutex
	id int
}

type Philosopher struct {
	id         int
	leftFork   *Fork
	rightFork  *Fork
	eatenCount int
}

func (p *Philosopher) dine(wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 3; i++ {
		p.think()

		// ❌ 错误方式：可能死锁
		// p.leftFork.mu.Lock()
		// p.rightFork.mu.Lock()

		// ✅ 正确方式：按 ID 排序加锁
		first, second := p.leftFork, p.rightFork
		if p.leftFork.id > p.rightFork.id {
			first, second = p.rightFork, p.leftFork
		}

		first.mu.Lock()
		second.mu.Lock()

		p.eat()

		second.mu.Unlock()
		first.mu.Unlock()
	}
}

func (p *Philosopher) think() {
	fmt.Printf("哲学家 %d: 🤔 思考中...\n", p.id)
	time.Sleep(time.Duration(100+p.id*10) * time.Millisecond)
}

func (p *Philosopher) eat() {
	p.eatenCount++
	fmt.Printf("哲学家 %d: 🍝 第 %d 次进餐\n", p.id, p.eatenCount)
	time.Sleep(time.Duration(100+p.id*10) * time.Millisecond)
}

func philosophersDining() {
	fmt.Println("\n【场景二】哲学家就餐问题（按 ID 排序加锁）")

	n := 5
	forks := make([]*Fork, n)
	philosophers := make([]*Philosopher, n)

	for i := 0; i < n; i++ {
		forks[i] = &Fork{id: i}
	}

	for i := 0; i < n; i++ {
		philosophers[i] = &Philosopher{
			id:        i,
			leftFork:  forks[i],
			rightFork: forks[(i+1)%n],
		}
	}

	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go philosophers[i].dine(&wg)
	}

	wg.Wait()
	fmt.Println("✅ 所有哲学家都完成了 3 次进餐")
}

// ============================================================
// 场景三：转账死锁
// ============================================================
type Account struct {
	id      int
	balance int
	mu      sync.Mutex
}

func transfer(from, to *Account, amount int) error {
	// ✅ 按账户 ID 排序加锁，避免死锁
	first, second := from, to
	if from.id > to.id {
		first, second = to, from
	}

	first.mu.Lock()
	defer first.mu.Unlock()

	second.mu.Lock()
	defer second.mu.Unlock()

	if from.balance < amount {
		return fmt.Errorf("余额不足")
	}

	from.balance -= amount
	to.balance += amount
	fmt.Printf("💰 转账成功：账户 %d → 账户 %d，金额 %d\n", from.id, to.id, amount)
	return nil
}

func demonstrateTransfer() {
	fmt.Println("\n【场景三】转账死锁预防（按 ID 排序）")

	acc1 := &Account{id: 1, balance: 1000}
	acc2 := &Account{id: 2, balance: 1000}

	var wg sync.WaitGroup
	wg.Add(2)

	// 并发转账
	go func() {
		defer wg.Done()
		transfer(acc1, acc2, 100)
	}()

	go func() {
		defer wg.Done()
		transfer(acc2, acc1, 50)
	}()

	wg.Wait()
	fmt.Printf("最终余额 - 账户1: %d, 账户2: %d\n", acc1.balance, acc2.balance)
	fmt.Println("✅ 转账完成，无死锁")
}

// ============================================================
// 主函数
// ============================================================
func main() {
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("      死锁演示与预防")
	fmt.Println("═══════════════════════════════════════")

	// 注意：第一个会死锁，需要手动 Ctrl+C 或等待超时检测
	fmt.Println("\n⚠️  警告：下面会演示真实死锁（2秒超时）")
	demonstrateDeadlock()

	// 解决方案
	solveByOrder()
	solveByTimeout()

	// 经典场景
	philosophersDining()
	demonstrateTransfer()

	fmt.Println("\n═══════════════════════════════════════")
	fmt.Println("✅ 所有测试完成")
	fmt.Println("═══════════════════════════════════════")
}

/*
════════════════════════════════════════════════════════════════
	💡 知识点总结
════════════════════════════════════════════════════════════════

1. 死锁的四个必要条件（同时满足才死锁）：
   1️⃣ 互斥：资源同时只能被一个线程使用
   2️⃣ 持有并等待：持有资源的同时等待其他资源
   3️⃣ 不可抢占：资源不能被强行剥夺
   4️⃣ 循环等待：存在资源申请的环路

2. 预防死锁的方法：
   ┌───────────────┬─────────────────────────┐
   │    方法       │         说明            │
   ├───────────────┼─────────────────────────┤
   │ 按序加锁      │ 破坏"循环等待"条件      │
   │ 超时机制      │ 破坏"持有并等待"        │
   │ TryLock       │ 加锁失败立即返回        │
   │ 一次性获取    │ 要么全拿到，要么全不拿  │
   │ 资源排序      │ 给资源编号，按序申请    │
   └───────────────┴─────────────────────────┘

3. Go 语言死锁检测：
   - runtime 会检测所有 goroutine 都阻塞的情况
   - 打印 "fatal error: all goroutines are asleep - deadlock!"
   - 只能检测全局死锁，无法检测部分死锁

4. TryLock 的实现思路：
   // 用 select + default 实现非阻塞
   select {
   case ch <- struct{}{}:
       return true  // 获取成功
   default:
       return false // 获取失败，立即返回
   }

5. 哲学家就餐问题的解法对比：
   ❌ 服务员方案：限制同时就餐人数（Go 中不常用）
   ❌ 奇偶方案：奇数哲学家先左后右，偶数先右后左
   ✅ 资源排序：按叉子 ID 排序加锁（最通用）

6. 实际项目中的建议：
   - 尽量减少锁的嵌套
   - 持有锁的时间尽量短
   - 能用 channel 就不用 mutex
   - 复杂场景考虑用无锁数据结构

7. 面试回答模板：
   "死锁有四个必要条件：互斥、持有并等待、不可抢占、
    循环等待。预防死锁最常用的方法是按固定顺序加锁，
    破坏循环等待条件。比如转账时，总是先锁 ID 小的
    账户。如果无法固定顺序，可以用 TryLock + 超时 + 
    重试的方式。Go 的 runtime 能检测全局死锁。"

8. 常见陷阱：
   ❌ defer unlock 的位置错误
   ❌ 忘记在所有返回路径上解锁
   ❌ 在持有锁的情况下调用可能阻塞的函数
   ❌ 锁的粒度太大，影响并发性能
*/
