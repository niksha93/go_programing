package main

import "fmt"

func main() {

	// common collection type
	// dynamic and can grow
	// []type{..}

	slice := []int{}

	fmt.Println(slice)

	slice = append(slice, 1)

	fmt.Println(slice)

	slice1 := []string{"jay", "verry"}

	fmt.Println("Result", slice1)
	fmt.Println("Len", len(slice1))
	fmt.Println("Cap", cap(slice1))
	fmt.Println("First element", slice1[0])
	fmt.Println("Last element", slice1[len(slice1)-1])

	slice1[1] = "priya"

	fmt.Println("Result After Update", slice1)

	var nums []int

	nums = append(nums, 10)
	fmt.Println("num:len", len(nums), cap(nums))
	nums = append(nums, 20, 30)
	fmt.Println("num:len", len(nums), cap(nums))

	fmt.Println("Nums", nums)

	nums = append(nums, 50)
	fmt.Println("num:len", len(nums), cap(nums))
	fmt.Println("Nums", nums)

}
