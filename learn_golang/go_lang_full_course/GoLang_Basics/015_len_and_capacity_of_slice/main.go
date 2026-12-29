package main

import "fmt"

func main() {

	score := make([]int, 0, 5)

	fmt.Print("len ", len(score))

	fmt.Print("cap ", cap(score))

	fmt.Print(" score ", score)
	fmt.Println()

	score = append(score, 100)
	fmt.Print("len ", len(score))

	fmt.Print(" cap ", cap(score))

	fmt.Print(" score after adding 100 ", score)
	fmt.Println()

	score = append(score, 200, 300)

	fmt.Print("len ", len(score))

	fmt.Print(" cap ", cap(score))

	fmt.Print(" score after adding 200 300", score)
	fmt.Println()

	score = append(score, 40, 50)
	fmt.Print("len ", len(score))

	fmt.Print(" cap ", cap(score))

	fmt.Print(" score after adding 40 50", score)
	fmt.Println()

	// if we are excedding the capacity then go grows as double of capicity
	score = append(score, 60)
	fmt.Print("len ", len(score))

	fmt.Print(" cap ", cap(score))

	fmt.Print(" score after adding 60", score)
	fmt.Println()

	todo := []string{"do work", "do job"}

	more_todo := []string{"go zum"}

	all_todo := append(todo, more_todo...)

	fmt.Println("all todo", all_todo)
}
