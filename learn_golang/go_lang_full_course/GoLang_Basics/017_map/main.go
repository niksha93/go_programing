package main

import "fmt"

func main() {

	// map[keyType]valuetype
	mapv := make(map[string]int)

	mapv["hello"] = 1
	mapv["hello1"] = 1

	fmt.Println(mapv)

	value, ok := mapv["hello"]

	fmt.Printf("value is  %d exits or not %t", value, ok)
	fmt.Println()

	delete(mapv, "hello1")
	delete(mapv, "hello2")

	fmt.Println(mapv)
}
