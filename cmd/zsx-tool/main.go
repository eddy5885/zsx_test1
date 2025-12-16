package main

import (
	"flag"
	"fmt"

	"github.com/eddy5885/zsx_test1"
)

func main() {
	var (
		operation string
		a         int
		b         int
	)

	flag.StringVar(&operation, "op", "add", "operation: add, subtract, multiply")
	flag.IntVar(&a, "a", 0, "first number")
	flag.IntVar(&b, "b", 0, "second number")
	flag.Parse()

	var result int
	switch operation {
	case "add":
		result = zsx_test1.Add(a, b)
		fmt.Printf("%d + %d = %d\n", a, b, result)
	case "subtract":
		result = zsx_test1.Subtract(a, b)
		fmt.Printf("%d - %d = %d\n", a, b, result)
	case "multiply":
		result = zsx_test1.Multiply(a, b)
		fmt.Printf("%d * %d = %d\n", a, b, result)
	default:
		fmt.Println("unknown operation:", operation)
	}
}
