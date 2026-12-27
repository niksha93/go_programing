### LRU Cache


# Go LRU Cache — Step-by-Step Guide

This guide walks through building a Least Recently Used (LRU) cache in Go from empty structs to a working `SIZE = 5` implementation, including a critical bug fix in `Remove`.

## Step 1: Define the Core Types and Constructors

Start with the doubly linked list node, the sentinel-backed queue, the hash map, and the cache wrapper.

```go
package main

import "fmt"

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
```

**Why sentinel nodes?** `Head` and `Tail` act as dummy boundaries so `Add` and `Remove` do not need special `nil` checks when the list is empty or has one item.

## Step 2: Implement `Remove` (With Pointer Fix)

In your earlier drafts, `right.Left = right` and `left.Right = left` pointed nodes back to themselves instead of splicing around `n`. Splice `left` and `right` together:

```go
func (c *Cache) Remove(n *Node) *Node {
	fmt.Print("Removing Node", n.Val)

	left := n.Left
	right := n.Right

	right.Left = left
	left.Right = right

	n.Left = nil
	n.Right = nil

	c.Queue.Length--
	delete(c.Hash, n.Val)

	return n
}
```

## Step 3: Implement `Add` and Eviction

Insert new or re-promoted nodes right after `Head` (the MRU end). If `Length` exceeds `SIZE`, evict the node before `Tail` (the LRU end).

```go
func (c *Cache) Add(n *Node) {
	fmt.Print("Adding: ", n.Val)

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
```

## Step 4: Implement `Check` and `Display`

`Check` promotes existing keys to the front or allocates a new node on a miss, then updates the map.

```go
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

func (c *Cache) Display() {
	c.Queue.Display()
}

func (q *Queue) Display() {
	fmt.Println()
	node := q.Head.Right

	fmt.Printf("Length:[%d][", q.Length)
	for i := 0; i < q.Length; i++ {
		fmt.Printf(" %s", node.Val)
		node = node.Right
	}
	fmt.Println("]")
}
```

## Step 5: Run a Trace (`main`)

```go
func main() {
	fmt.Println("Starting Cache")

	cache := NewCache()
	values := []string{"1", "2", "3", "4", "5", "4", "9"}
	for _, word := range values {
		cache.Check(word)
		cache.Display()
	}
}
```

### Expected Order After Each `Check`

| Input | Action | MRU -> LRU Order | Evicted |
| :--- | :--- | :--- | :--- |
| `"1"` | Add | `1` | — |
| `"2"` | Add | `2, 1` | — |
| `"3"` | Add | `3, 2, 1` | — |
| `"4"` | Add | `4, 3, 2, 1` | — |
| `"5"` | Add | `5, 4, 3, 2, 1` | — |
| `"4"` | Hit -> Move to front | `4, 5, 3, 2, 1` | — |
| `"9"` | Add -> Exceeds `SIZE=5` | `9, 4, 5, 3, 2` | `1` |