package main

import "fmt"

type TreeNode[T any] struct {
	data  T
	left  *TreeNode[T]
	right *TreeNode[T]
}

type Stack[T1 any] struct {
	Items []T1
}

func (s *Stack[T1]) PushItem(v T1) {
	s.Items = append(s.Items, v)
}

func (s *Stack[T1]) PopItem() (T1, bool) {
	var zero T1
	length := len(s.Items)
	if length == 0 {
		return zero, false
	}
	val := s.Items[length-1]
	s.Items = s.Items[:length-1]
	return val, true
}

type Pair[T any] struct {
	node  *TreeNode[T]
	state int // 1: pre, 2: in, 3: post
}

func (root *TreeNode[T]) PreInPostTraversal() (pre, inOrder, post []T) {
	if root == nil {
		return nil, nil, nil
	}

	stack := Stack[Pair[T]]{}
	stack.PushItem(Pair[T]{node: root, state: 1})

	for len(stack.Items) > 0 {
		it, ok := stack.PopItem()
		if !ok {
			break
		}

		// This is part of pre: increment 1 -> 2, push back, push left child.
		if it.state == 1 {
			pre = append(pre, it.node.data)
			it.state++
			stack.PushItem(it)

			if it.node.left != nil {
				stack.PushItem(Pair[T]{node: it.node.left, state: 1})
			}
		} else if it.state == 2 { // This is part of in: increment 2 -> 3, push back, push right child.
			inOrder = append(inOrder, it.node.data)
			it.state++
			stack.PushItem(it)

			if it.node.right != nil {
				stack.PushItem(Pair[T]{node: it.node.right, state: 1})
			}
		} else { // Don't push it back again.
			post = append(post, it.node.data)
		}
	}

	return pre, inOrder, post
}

func main() {
	root := &TreeNode[int]{data: 1}
	root.left = &TreeNode[int]{data: 2}
	root.right = &TreeNode[int]{data: 3}
	root.left.left = &TreeNode[int]{data: 4}
	root.left.right = &TreeNode[int]{data: 5}
	root.right.left = &TreeNode[int]{data: 6}
	root.right.right = &TreeNode[int]{data: 7}

	pre, inOrder, post := root.PreInPostTraversal()
	fmt.Println("Pre: ", pre)
	fmt.Println("In:  ", inOrder)
	fmt.Println("Post:", post)
}
