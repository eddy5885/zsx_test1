package main

import (
	"fmt"

	"github.com/eddy5885/zsx_test1"
)

func main() {
	fmt.Println("=== zsx_test1 包使用 demo ===\n")

	// 示例数据
	a := 10
	b := 3

	// 加法
	sum := zsx_test1.Add(a, b)
	fmt.Printf("Add: %d + %d = %d\n", a, b, sum)

	// 减法
	diff := zsx_test1.Subtract(a, b)
	fmt.Printf("Subtract: %d - %d = %d\n", a, b, diff)

	// 乘法
	product := zsx_test1.Multiply(a, b)
	fmt.Printf("Multiply: %d * %d = %d\n", a, b, product)

	// 复杂计算示例
	fmt.Println("\n=== 复杂计算示例 ===")

	// 计算 (10 + 5) * 2 = 30
	step1 := zsx_test1.Add(10, 5)
	result := zsx_test1.Multiply(step1, 2)
	fmt.Printf("(10 + 5) * 2 = %d\n", result)

	// 计算 (20 - 8) + 3 = 15
	step2 := zsx_test1.Subtract(20, 8)
	result2 := zsx_test1.Add(step2, 3)
	fmt.Printf("(20 - 8) + 3 = %d\n", result2)
}
