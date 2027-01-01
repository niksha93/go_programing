package main

import "fmt"

func main() {

	defer f1()
	defer f2()
	defer f3()

}

func f1() {
	fmt.Println("f1 called")
}

func f2() {
	fmt.Println("f2 called")

}

func f3() {
	fmt.Println("f3 called")
}
