package main

import "fmt"

type User struct {
	Age  int
	Name string
}

// val receiver means this method recives a copy of the user
func (user User) Hello() string {

	return fmt.Sprintf("Hello %s", user.Name)

}

func main() {

	user := User{Age: 23, Name: "Jay"}

	fmt.Println(user.Hello())

}
