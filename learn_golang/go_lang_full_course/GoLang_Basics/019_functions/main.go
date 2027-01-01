package main

import "fmt"

func main() {
	fmt.Println("function main called")
	another()
	sum := sum(1, 3)
	fmt.Println("sum of 2 numbers", sum)

	sum1, mul := sumAndProduct(6, 2)
	fmt.Println("sum and product numbers", sum1, mul)

	_, mul1 := sumAndProduct(6, 2)
	fmt.Println("only product numbers", mul1)

}

func another() {
	fmt.Println("another called")
}

func sum(value1 int, value2 int) int {
	fmt.Println("sum called")
	return value1 + value2
}

func mutiply(value1 int, value2 int) int {
	fmt.Println("mutiply called")
	return value1 * value2
}

func sumAndProduct(value1 int, value2 int) (int, int) {
	return sum(value1, value2), mutiply(value1, value2)
}
