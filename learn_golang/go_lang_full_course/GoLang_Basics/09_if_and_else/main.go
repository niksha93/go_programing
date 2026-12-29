package main

import "fmt"

func main() {
	score := 72

	if score > 75 {
		fmt.Println("more then 75")
	} else {
		fmt.Println("less than 75")
	}

	if score >= 90 {
		fmt.Println("Grade A")
	} else if score >= 75 {
		fmt.Println("Grade B")
	} else if score >= 60 {
		fmt.Println("Grade C")
	} else {
		fmt.Println("Grade D")
	}
}
