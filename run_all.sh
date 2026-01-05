#!/bin/bash

# Go 并发编程教程 - 一键运行所有示例
# 作者：AI 编程助手
# 日期：2026-01-05

echo "════════════════════════════════════════════════════════════════"
echo "          Go 并发编程教程 - 运行所有示例"
echo "════════════════════════════════════════════════════════════════"
echo ""

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 运行单个测试
run_test() {
    local num=$1
    local name=$2
    local dir=$3
    
    echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${GREEN}测试 ${num}：${name}${NC}"
    echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""
    
    if go run ${dir}/main.go; then
        echo ""
        echo -e "${GREEN}✅ 测试 ${num} 完成${NC}"
    else
        echo ""
        echo -e "${RED}❌ 测试 ${num} 失败${NC}"
    fi
    
    echo ""
    echo "按 Enter 继续下一个测试..."
    read
    echo ""
}

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo -e "${RED}错误：未找到 Go 环境，请先安装 Go${NC}"
    exit 1
fi

echo "Go 版本：$(go version)"
echo ""
echo "按 Enter 开始运行测试..."
read
echo ""

# 运行所有测试
run_test "1" "单例模式（Singleton）" "01_singleton"
run_test "2" "生产者-消费者（Producer-Consumer）" "02_producer_consumer"
run_test "3" "交替打印 ABC（Print ABC）" "03_print_abc"
run_test "4" "死锁演示（Deadlock）" "04_deadlock"
run_test "5" "并发任务控制（Concurrent Tasks）" "05_concurrent_tasks"

echo "════════════════════════════════════════════════════════════════"
echo -e "${GREEN}          🎉 所有测试运行完成！${NC}"
echo "════════════════════════════════════════════════════════════════"
echo ""
echo "下一步建议："
echo "  1. 阅读 CHEATSHEET.md 进行复习"
echo "  2. 查看 EXERCISES.md 做进阶练习"
echo "  3. 参考 VISUAL_GUIDE.md 加深理解"
echo ""
echo "祝你面试顺利！💪"
echo ""
