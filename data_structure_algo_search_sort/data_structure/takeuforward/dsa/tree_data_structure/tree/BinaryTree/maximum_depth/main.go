package main

import "fmt"

type TreeNode[T any] struct {
	Data  T
	Left  *TreeNode[T]
	Right *TreeNode[T]
}

func (root *TreeNode[T]) MaxDepth() int {

	if root == nil {
		return 0
	}

	lh := root.Left.MaxDepth()
	rh := root.Right.MaxDepth()

	return 1 + max(lh, rh)

}

func main() {

	node := TreeNode[int]{Data: 1}

	left := TreeNode[int]{Data: 2}

	right := TreeNode[int]{
		Data:  3,
		Left:  &TreeNode[int]{Data: 4, Left: &TreeNode[int]{Data: 5}},
		Right: &TreeNode[int]{Data: 6},
	}

	node.Left = &left
	node.Right = &right

	fmt.Println(node.MaxDepth())

}
