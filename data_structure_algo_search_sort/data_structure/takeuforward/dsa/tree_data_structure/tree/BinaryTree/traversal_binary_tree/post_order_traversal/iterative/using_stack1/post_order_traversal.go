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

func (s *Stack[T1]) PeekItem() (T1, bool) {
	var zero T1
	if len(s.Items) == 0 {
		return zero, false
	}
	return s.Items[len(s.Items)-1], true
}

func (root *TreeNode[T]) InOrderTraversal() {
	if root == nil {
		return
	}

	var result []T
	stack := Stack[*TreeNode[T]]{}
	curr := root

	for curr != nil || len(stack.Items) > 0 {
		for curr != nil {
			stack.PushItem(curr)
			curr = curr.left
		}

		node, ok := stack.PopItem()
		if !ok {
			break
		}

		result = append(result, node.data)
		curr = node.right
	}

	fmt.Println(result)
}

func (root *TreeNode[T]) PostOrderTraversal() {
	if root == nil {
		return
	}

	var result []T
	stack := Stack[*TreeNode[T]]{}
	curr := root
	var lastVisited *TreeNode[T]

	for curr != nil || len(stack.Items) > 0 {
		for curr != nil {
			stack.PushItem(curr)
			curr = curr.left
		}

		top, ok := stack.PeekItem()
		if !ok {
			break
		}

		if top.right != nil && lastVisited != top.right {
			curr = top.right
		} else {
			node, ok := stack.PopItem()
			if !ok {
				break
			}
			result = append(result, node.data)
			lastVisited = node
		}
	}

	fmt.Println(result)
}

func main() {
	root := TreeNode[int]{data: 1}

	left := &TreeNode[int]{data: 2}
	left.left = &TreeNode[int]{data: 4}
	left.right = &TreeNode[int]{data: 5}

	right := &TreeNode[int]{data: 3}
	right.left = &TreeNode[int]{data: 6}
	right.right = &TreeNode[int]{data: 7}

	root.left = left
	root.right = right

	root.InOrderTraversal()
	root.PostOrderTraversal()
}
