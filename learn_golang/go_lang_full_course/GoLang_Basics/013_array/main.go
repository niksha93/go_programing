package main

import "fmt"

func main() {
	// fixed and can not grow
	var marks [3]int

	marks[0] = 1
	marks[1] = 20

	fmt.Println("len", len(marks))
	fmt.Println("Capacity", cap(marks))

	fmt.Println("Marks", marks)

	// array literal

	res := [5]int{1, 2, 3, 4, 5}

	fmt.Println(res)

	fmt.Println("len", len(res))
	fmt.Println("Capacity", cap(res))
}
