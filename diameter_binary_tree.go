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
Given the root of a binary tree, return the length of the diameter of the tree.

The diameter of a binary tree is the length of the longest path between any two nodes in a tree. This path may or may not pass through the root.

The length of a path between two nodes is represented by the number of edges between them.
*/
func diameterOfTree(root *TreeNode) int {
	if root == nil {
		return 0
	}
	maxDiameter := 0

	var calDiameter func(node *TreeNode) int
	calDiameter = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		leftHeight := calDiameter(node.Left)
		rightHeight := calDiameter(node.Right)
		if maxDiameter < (leftHeight + rightHeight) {
			maxDiameter = leftHeight + rightHeight
		}

		return 1 + max(calDiameter(node.Left), calDiameter(node.Right))
	}

	calDiameter(root)
	return maxDiameter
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

	fmt.Print("Diameter of tree: ")
	diameter := diameterOfTree(root)
	fmt.Println(diameter)
}

