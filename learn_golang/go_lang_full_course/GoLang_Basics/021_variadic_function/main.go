package main

import "fmt"

func sumAll(nums ...int) (total int) {
	fmt.Println("Suming")

	for _, n := range nums {
		total += n
	}
	return
}

func main() {

	fmt.Println("sum of 3 number", sumAll(1, 2, 3))
	fmt.Println("sum of 4 number", sumAll(1, 2, 3, 4))

	res := func(n int) int {
		return n * 2
	}(5)

	fmt.Println("annonimus caled", res)

}
