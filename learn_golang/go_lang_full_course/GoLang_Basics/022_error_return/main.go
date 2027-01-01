package main

import (
	"fmt"
	"log"
	"strconv"
)

func main() {

	// go don't use exception for normal failure
	// functions -> return erors as normal return values

	// val,err := something()
	// if err != nil{ handle the err}

	value := divide(1, 2)
	fmt.Println(value)

	if err := run(); err != nil {
		log.Fatal(err)
	}

}

func divide(val int, val2 int) int {
	return val / val2
}

func run() error {

	_, err := parseLevel("13")

	if err != nil {
		return err
	}
	return nil

}

func parseLevel(input string) (int, error) {
	// (parsedvalue,err)
	// nil error -> no error
	// non nil error -> failure
	parsedvalue, err := strconv.Atoi(input)
	if err != nil {
		return parsedvalue, fmt.Errorf("level must be a number")
	}

	if parsedvalue < 1 || parsedvalue > 5 {
		return 0, fmt.Errorf("value should be from 1 to 5")
	}
	return parsedvalue, nil

}
