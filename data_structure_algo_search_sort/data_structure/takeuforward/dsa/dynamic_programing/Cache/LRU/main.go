package main

import (
	"fmt"
)

const SIZE = 5

type Node struct {
	Val   string
	Left  *Node
	Right *Node
}

type Queue struct {
	Head   *Node
	Tail   *Node
	Length int
}

type Hash map[string]*Node

type Cache struct {
	Queue Queue
	Hash  Hash
}

func NewCache() Cache {
	return Cache{
		Queue: NewQueue(),
		Hash:  Hash{},
	}
}

func NewQueue() Queue {
	head := &Node{}
	tail := &Node{}

	head.Right = tail
	tail.Left = head

	return Queue{
		Head: head,
		Tail: tail,
	}
}

func (c *Cache) Check(s string) {
	var n *Node

	if existing, ok := c.Hash[s]; ok {
		n = c.Remove(existing)
	} else {
		n = &Node{Val: s}
	}

	c.Add(n)
	c.Hash[s] = n
}

func (c *Cache) Remove(n *Node) *Node {
	fmt.Printf("Removing Node %s\n", n.Val)

	left := n.Left
	right := n.Right

	right.Left = left
	left.Right = right

	n.Left = nil
	n.Right = nil

	c.Queue.Length -= 1
	delete(c.Hash, n.Val)

	return n
}

func (c *Cache) Add(n *Node) {
	fmt.Printf("Adding: %s\n", n.Val)

	tmp := c.Queue.Head.Right

	c.Queue.Head.Right = n
	n.Left = c.Queue.Head
	n.Right = tmp
	tmp.Left = n

	c.Queue.Length++

	if c.Queue.Length > SIZE {
		c.Remove(c.Queue.Tail.Left)
	}
}

func (c *Cache) Display() {
	c.Queue.Display()
}

func (q *Queue) Display() {
	node := q.Head.Right

	fmt.Printf("Length:[%d][", q.Length)
	for i := 0; i < q.Length; i++ {
		fmt.Printf(" %s", node.Val)
		node = node.Right
	}
	fmt.Println("]")
}

func main() {
	fmt.Println("Starting Cache")

	cache := NewCache()
	values := []string{"1", "2", "3", "4", "5", "4", "9"}
	for _, word := range values {
		cache.Check(word)
		cache.Display()
	}
}
