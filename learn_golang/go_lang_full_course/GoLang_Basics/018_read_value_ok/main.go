package main

import (
	"fmt"
)

func main() {
	points := map[string]int{
		"a": 10,
		"b": 0,
	}

	slices := []string{"a", "b", "c"}

	fmt.Println("a", points["a"])
	fmt.Println("b", points["b"])
	fmt.Println("c", points["c"])

	value_b, ok_b := points["b"]

	fmt.Println("value and ok", value_b, ok_b)

	value_c, ok_c := points["c"]

	fmt.Println("value and ok", value_c, ok_c)

	for key, value := range points {
		fmt.Println(key, value)
	}

	fmt.Println("slices", slices)

	for _, slice := range slices {
		value, ok := points[slice]
		if ok {
			fmt.Printf("map me hai key %s and value is %d ", slice, value)
			fmt.Println()
		} else {
			fmt.Printf("map me nahi hai key %s  ", slice)
		}
	}

}
