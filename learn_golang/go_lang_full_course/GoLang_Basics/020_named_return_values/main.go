package main

import "fmt"

func operation(va1 int, val2 int) (divide int, add int) {
	divide = va1 / val2

	add = va1 + val2
	return
}

func main() {

	fmt.Println("Named return values")

	v, v2 := operation(12, 5)
	fmt.Println("divide and add", v, v2)

}
