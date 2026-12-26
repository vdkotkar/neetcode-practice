package main

import (
	"fmt"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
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

/*
Given the root of a binary tree, return its maximum depth.

A binary tree's maximum depth is the number of nodes along the longest path from the root node down to the farthest leaf node.
*/
func maxDepthTree(root *TreeNode) int {
	if root == nil {
		return 0
	}

	return 1 + max(maxDepthTree(root.Left), maxDepthTree(root.Right))
}

func main() {
	var root *TreeNode
	values := []int{50, 30, 70, 20, 40, 60, 80, 90}
	for _, v := range values {
		root = Insert(root, v)
	}

	fmt.Print("In-Order DFS: ")
	InOrderDFS(root)
	fmt.Println()

	fmt.Print("Max depth of tree: ")
	depth := maxDepthTree(root)
	fmt.Println(depth)
}

