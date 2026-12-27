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

func (root *TreeNode[T]) PreOrderTraversal() {
	if root == nil {
		return
	}

	preOrderIterative := []T{}
	stack := &Stack[*TreeNode[T]]{}
	stack.PushItem(root)

	for len(stack.Items) > 0 {
		top, ok := stack.PopItem()
		if !ok {
			break
		}
		preOrderIterative = append(preOrderIterative, top.data)

		if top.right != nil {
			stack.PushItem(top.right)
		}
		if top.left != nil {
			stack.PushItem(top.left)
		}
	}

	fmt.Println(preOrderIterative)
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

	root.PreOrderTraversal()
}
