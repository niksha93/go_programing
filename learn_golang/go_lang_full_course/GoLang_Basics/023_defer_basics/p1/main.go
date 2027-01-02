package main

import (
	"errors"
	"fmt"
)

func main() {

	fmt.Println(doWork(true))
	fmt.Println("-----")
	fmt.Println(doWork(false))

}

func doWork(success bool) error {

	fmt.Println("started work")
	defer fmt.Println("defer called")

	if !success {
		fmt.Println("success nahi hua")
		return errors.New("kuch to issue hue")
	}

	fmt.Println("doing work")
	fmt.Println("done work")
	return nil
}
