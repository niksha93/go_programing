package main

import "fmt"

func main() {

	for i := 1; i <= 10; i++ {
		fmt.Println("counter ", i)
	}

	n := 10

	sum := 0

	for i := 1; i <= n; i++ {
		sum = sum + i
	}
	fmt.Println(sum)
}
