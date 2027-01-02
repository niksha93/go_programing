package main

import "fmt"

func main() {

	// Pointer store the memory address of any value

	// &x -> address of x (makes a pointer)

	// *p  -> derefernce (go to address and read/write)

	score := 10
	fmt.Println("before: ", score)
	addScore(&score)
	fmt.Println("aftre: ", score)
	score = score + 10
	fmt.Println("after: ", score)

}

func addScore(score *int) {
	*score = *score + 10
}
