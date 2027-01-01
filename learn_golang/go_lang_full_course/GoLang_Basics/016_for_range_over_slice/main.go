package main

import "fmt"

func main() {

	slice1 := []int{10, 20, 45, 50, 60}

	fmt.Println(slice1)

	for _, v := range slice1 {
		fmt.Println("value", v)
	}

	sum := 0

	for _, v := range slice1 {
		sum += v
	}

	fmt.Println("sum of slice values", sum)

}
