package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func (user *User) Hello() string {

	return fmt.Sprintf("hello  %s", user.Name)

}

func (user *User) UpdateAge() {
	user.Age++
}

func main() {

	user := User{Name: "Nikhil", Age: 32}

	fmt.Println(user.Hello())

	fmt.Println(user)

	user.UpdateAge()

	fmt.Println(user)

}
