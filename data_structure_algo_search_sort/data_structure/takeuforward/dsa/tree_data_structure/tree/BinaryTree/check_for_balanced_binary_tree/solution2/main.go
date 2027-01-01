package main

import (
	"fmt"
)

type TreeNode[T any] struct {
	Data  T
	Left  *TreeNode[T]
	Right *TreeNode[T]
}

func (root *TreeNode[T]) check_balanced_b_tree() bool {

	if root.heightBinaryTree() == -1 {
		return false
	}
	return true

}

func (root *TreeNode[T]) heightBinaryTree() int {

	if root == nil {
		return 0
	}
	fmt.Println("heightBinaryTree checking", root.Data)

	lh := root.Left.heightBinaryTree()
	if lh == -1 {
		return -1
	}
	rh := root.Right.heightBinaryTree()
	if rh == -1 {
		return -1
	}

	if lh-rh > 1 {
		return -1
	}

	return 1 + max(lh, rh)

}

func main() {

	root := TreeNode[int]{Data: 3}

	left := TreeNode[int]{
		Data: 9,
	}

	right := TreeNode[int]{
		Data:  20,
		Left:  &TreeNode[int]{Data: 15},
		Right: &TreeNode[int]{Data: 7},
	}

	root.Left = &left
	root.Right = &right

	fmt.Println("Check for balanced binary Tree", root.check_balanced_b_tree())

	root1 := TreeNode[int]{Data: 1}

	left1 := TreeNode[int]{
		Data: 3,
		Left: &TreeNode[int]{
			Data:  5,
			Left:  &TreeNode[int]{Data: 7},
			Right: &TreeNode[int]{Data: 6},
		},
		Right: &TreeNode[int]{Data: 4},
	}

	right1 := TreeNode[int]{
		Data: 2,
	}

	root1.Left = &left1
	root1.Right = &right1

	fmt.Println("Check for balanced binary Tree", root1.check_balanced_b_tree())

	root2 := &TreeNode[int]{
		Data: 1,
		Left: &TreeNode[int]{
			Data: 2,
			Left: &TreeNode[int]{
				Data: 3,
				Left: &TreeNode[int]{
					Data: 9,
				},
			},
		},
		Right: &TreeNode[int]{
			Data: 4,
			Left: &TreeNode[int]{Data: 5},
			Right: &TreeNode[int]{
				Data: 6,
				Right: &TreeNode[int]{
					Data:  7,
					Right: &TreeNode[int]{Data: 8},
				},
			},
		},
	}

	fmt.Println("Check for balanced binary Tree", root2.check_balanced_b_tree())

}
