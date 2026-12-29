package main

import "fmt"

func main() {
	var city string
	city = "London"

	fmt.Println(city)

	var city1 = "jaipur" // inferred to string

	fmt.Println(city1)

	village := "pune"

	fmt.Println(village)

	like, comment := 10, 30

	fmt.Println(like, comment)
}
