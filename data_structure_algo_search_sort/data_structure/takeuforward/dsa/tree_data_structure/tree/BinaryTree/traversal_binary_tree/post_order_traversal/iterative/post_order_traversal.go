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

func (root *TreeNode[T]) PostOrderTraversal() {
	if root == nil {
		return
	}

	stack1 := &Stack[*TreeNode[T]]{}
	stack2 := &Stack[*TreeNode[T]]{}

	stack1.PushItem(root)

	for len(stack1.Items) > 0 {
		curr, ok := stack1.PopItem()
		if !ok {
			break
		}
		stack2.PushItem(curr)

		if curr.left != nil {
			stack1.PushItem(curr.left)
		}
		if curr.right != nil {
			stack1.PushItem(curr.right)
		}
	}

	result := make([]T, 0, len(stack2.Items))
	for len(stack2.Items) > 0 {
		curr, ok := stack2.PopItem()
		if !ok {
			break
		}
		result = append(result, curr.data)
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

	root.PostOrderTraversal() // [4 5 2 6 7 3 1]
}
