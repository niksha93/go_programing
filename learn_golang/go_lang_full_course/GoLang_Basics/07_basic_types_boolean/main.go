package main

import "fmt"

func main() {
	isLogged := true
	isAdmin := false
	hasSubscribe := true

	canOpenDashborad := isLogged && hasSubscribe

	candeletePost := isAdmin || (isLogged && hasSubscribe)

	fmt.Println(canOpenDashborad)

	fmt.Println(candeletePost)

	age := 2

	if age > 18 {
		fmt.Println(" is Adult")
	} else {
		fmt.Println("not Adult")
	}

}
