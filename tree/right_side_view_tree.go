package main

import (
	"fmt"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
Given the root of a binary tree, imagine yourself standing on the right side of it, return the values of the nodes you can see ordered from top to bottom.
*/
func rightSideView(root *TreeNode) []int {
	rsView := make([]int, 0)
	if root == nil {
		return rsView
	}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		qLen := len(queue)
		for i := 0; i < qLen; i++ {
			// pop element from queue
			node := queue[0]
			queue = queue[1:]
			if i == qLen-1 {
				rsView = append(rsView, node.Val)
			}

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}

	}

	return rsView
}

// Insert adds a new value to the BST and returns the updated root.
func Insert(root *TreeNode, val int) *TreeNode {
	if root == nil {
		newNode := &TreeNode{
			Val: val,
		}
		root = newNode
		return root
	}

	if val < root.Val {
		root.Left = Insert(root.Left, val)
	} else if val > root.Val {
		root.Right = Insert(root.Right, val)
	}
	// return if value already exists
	return root
}

// InOrderDFS prints values in sorted ascending order (Left -> Root -> Right).
func InOrderDFS(root *TreeNode) {
	if root == nil {
		return
	}
	InOrderDFS(root.Left)
	fmt.Printf("%d ", root.Val)
	InOrderDFS(root.Right)
}

func main() {
	var root *TreeNode
	values := []int{10, 12, 14, 8, 6, 7, 5}
	for _, v := range values {
		root = Insert(root, v)
	}

	fmt.Print("In-Order DFS tree: ")
	InOrderDFS(root)
	fmt.Println()

	fmt.Print("Right side view of tree:")
	rsv := rightSideView(root)
	fmt.Println(rsv)
}

