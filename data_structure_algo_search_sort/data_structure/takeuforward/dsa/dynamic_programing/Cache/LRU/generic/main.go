package main

import (
	"fmt"
	"strings"
)

type Node[T comparable] struct {
	Val   T
	Left  *Node[T]
	Right *Node[T]
}

type Queue[T comparable] struct {
	Head   *Node[T]
	Tail   *Node[T]
	Length int
}

type Cache[T comparable] struct {
	Capacity int
	Queue    Queue[T]
	Hash     map[T]*Node[T]
}

func NewCache[T comparable](capacity int) *Cache[T] {
	head := &Node[T]{}
	tail := &Node[T]{}
	head.Right = tail
	tail.Left = head

	return &Cache[T]{
		Capacity: capacity,
		Queue:    Queue[T]{Head: head, Tail: tail},
		Hash:     make(map[T]*Node[T], capacity),
	}
}

func (c *Cache[T]) Check(val T) {
	var (
		n       *Node[T]
		status  = "MISS"
		evicted string
	)

	if existing, ok := c.Hash[val]; ok {
		status = "HIT "
		n = c.Remove(existing)
	} else {
		n = &Node[T]{Val: val}
	}

	evicted = c.Add(n)
	c.Hash[val] = n

	fmt.Printf("  %-4s | input: %-12v | %-26s | evicted: %s\n",
		status, val, c.FormatOrder(), evicted)
}

func (c *Cache[T]) Remove(n *Node[T]) *Node[T] {
	left, right := n.Left, n.Right
	left.Right = right
	right.Left = left
	n.Left, n.Right = nil, nil

	c.Queue.Length--
	delete(c.Hash, n.Val)
	return n
}

func (c *Cache[T]) Add(n *Node[T]) string {
	first := c.Queue.Head.Right
	c.Queue.Head.Right = n
	n.Left = c.Queue.Head
	n.Right = first
	first.Left = n
	c.Queue.Length++

	if c.Queue.Length > c.Capacity {
		old := c.Remove(c.Queue.Tail.Left)
		return fmt.Sprintf("%v", old.Val)
	}
	return "-"
}

func (c *Cache[T]) FormatOrder() string {
	items := make([]string, 0, c.Queue.Length)
	curr := c.Queue.Head.Right
	for i := 0; i < c.Queue.Length; i++ {
		items = append(items, fmt.Sprintf("%v", curr.Val))
		curr = curr.Right
	}
	return fmt.Sprintf("MRU [%s] LRU", strings.Join(items, " <- "))
}

func (c *Cache[T]) PrintHeader(title string) {
	fmt.Printf("\n%s (capacity: %d)\n", title, c.Capacity)
	fmt.Println("  " + strings.Repeat("-", 78))
}

func main() {
	strCache := NewCache[string](5)
	strCache.PrintHeader("String Cache")
	for _, word := range []string{"1", "2", "3", "4", "5", "4", "9"} {
		strCache.Check(word)
	}

	type User struct {
		ID   int
		Name string
	}
	userCache := NewCache[User](2)
	userCache.PrintHeader("User Cache")
	for _, u := range []User{
		{1, "Alice"},
		{2, "Bob"},
		{1, "Alice"},
		{3, "Cara"},
	} {
		userCache.Check(u)
	}
}
