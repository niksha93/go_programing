package main

import "fmt"

type Student struct {
	name string
}

// struct groups related fields into one types

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {
	student := Student{name: "nikhil"}

	fmt.Println(student)

	user := User{
		ID:    1,
		Name:  "nikhil",
		Email: "mail@gamil.com",
		Age:   32,
	}

	//user.Email = "jay@gamilc.om"

	fmt.Println(user)
}
