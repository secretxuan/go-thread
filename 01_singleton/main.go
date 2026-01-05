package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

/*
════════════════════════════════════════════════════════════════
	题目：单例模式实现
════════════════════════════════════════════════════════════════

🎯 核心思路：
	保证一个类只有一个实例，并提供全局访问点

📚 Go 实现方式对比：
	1. 懒汉式 - 双重检查锁（DCL）
	2. 饿汉式 - 包加载时初始化
	3. sync.Once - Go 推荐方式（最优）

⚠️ 注意事项：
	- Go 没有 volatile，用 atomic 或 sync.Once
	- 不要用简单的 if 判空（有并发问题）
*/

// ============================================================
// 方法一：双重检查锁（DCL）- 使用 atomic
// ============================================================
type Singleton1 struct {
	data string
}

var (
	instance1 *Singleton1
	mu1       sync.Mutex
	// Go 中用 atomic 代替 Java 的 volatile
	initialized1 int32
)

func GetInstance1() *Singleton1 {
	// 第一次检查：避免每次都加锁（性能优化）
	if atomic.LoadInt32(&initialized1) == 0 {
		mu1.Lock()
		defer mu1.Unlock()

		// 第二次检查：防止多个goroutine同时通过第一次检查
		if atomic.LoadInt32(&initialized1) == 0 {
			instance1 = &Singleton1{data: "DCL Singleton"}
			// 设置标志位，禁止指令重排
			atomic.StoreInt32(&initialized1, 1)
			fmt.Println("✅ DCL 方式：创建实例")
		}
	}
	return instance1
}

// ============================================================
// 方法二：饿汉式 - 包初始化时创建
// ============================================================
type Singleton2 struct {
	data string
}

// 在包加载时就初始化（线程安全）
var instance2 = &Singleton2{data: "Eager Singleton"}

func GetInstance2() *Singleton2 {
	return instance2
}

// ============================================================
// 方法三：sync.Once - Go 推荐方式（最优）
// ============================================================
type Singleton3 struct {
	data string
}

var (
	instance3 *Singleton3
	once      sync.Once
)

func GetInstance3() *Singleton3 {
	// Once.Do 保证函数只执行一次，且线程安全
	once.Do(func() {
		instance3 = &Singleton3{data: "sync.Once Singleton"}
		fmt.Println("✅ sync.Once 方式：创建实例")
	})
	return instance3
}

// ============================================================
// ❌ 错误示范：简单的懒汉式（线程不安全）
// ============================================================
type SingletonBad struct {
	data string
}

var instanceBad *SingletonBad

func GetInstanceBad() *SingletonBad {
	// ❌ 并发时可能创建多个实例！
	if instanceBad == nil {
		instanceBad = &SingletonBad{data: "Bad Singleton"}
		fmt.Println("⚠️ 错误方式：创建实例")
	}
	return instanceBad
}

// ============================================================
// 测试代码
// ============================================================
func main() {
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("     Go 单例模式三种实现方式")
	fmt.Println("═══════════════════════════════════════")

	// 测试 DCL 方式
	fmt.Println("【方法一】双重检查锁（DCL + atomic）")
	testConcurrency("DCL", func() interface{} {
		return GetInstance1()
	})

	// 测试饿汉式
	fmt.Println("\n【方法二】饿汉式（包初始化）")
	fmt.Println("✅ 包加载时已创建实例")
	for i := 0; i < 3; i++ {
		fmt.Printf("调用 %d: %p\n", i+1, GetInstance2())
	}

	// 测试 sync.Once（推荐）
	fmt.Println("\n【方法三】sync.Once（推荐 ⭐）")
	testConcurrency("Once", func() interface{} {
		return GetInstance3()
	})

	// 错误示范
	fmt.Println("\n【错误示范】简单懒汉式（线程不安全）")
	testConcurrency("Bad", func() interface{} {
		return GetInstanceBad()
	})
}

// 并发测试工具函数
func testConcurrency(name string, getInstance func() interface{}) {
	var wg sync.WaitGroup
	instances := make([]interface{}, 10)

	// 启动 10 个并发 goroutine
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			instances[index] = getInstance()
		}(i)
	}
	wg.Wait()

	// 检查是否所有实例地址相同
	firstAddr := fmt.Sprintf("%p", instances[0])
	allSame := true
	for i := 1; i < len(instances); i++ {
		if fmt.Sprintf("%p", instances[i]) != firstAddr {
			allSame = false
			break
		}
	}

	if allSame {
		fmt.Printf("✅ 测试通过：10 个并发调用返回同一实例 (%p)\n", instances[0])
	} else {
		fmt.Println("❌ 测试失败：并发创建了多个实例！")
		for i, inst := range instances {
			fmt.Printf("   实例 %d: %p\n", i, inst)
		}
	}
}

/*
════════════════════════════════════════════════════════════════
	💡 知识点总结
════════════════════════════════════════════════════════════════

1. 为什么需要双重检查？
   第一次检查：避免每次都加锁（性能）
   第二次检查：防止竞态条件创建多个实例

2. atomic 的作用（对应 Java 的 volatile）
   - LoadInt32：读取时保证可见性
   - StoreInt32：写入时保证可见性和顺序性
   - 防止指令重排导致的半初始化对象

3. sync.Once 的优势
   - 底层用原子操作，性能更好
   - 代码更简洁，不易出错
   - Go 官方推荐方式 ⭐

4. 面试回答模板：
   "Go 实现单例推荐用 sync.Once，它内部用原子操作保证
    函数只执行一次且线程安全。如果要模拟 Java 的 DCL，
    需要用 atomic 包来实现类似 volatile 的效果。"
*/
