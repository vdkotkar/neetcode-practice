package main

import (
	"fmt"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

/*
Given a binary tree, determine if it is height-balanced.

A height-balanced binary tree is a binary tree in which the depth of the two subtrees of every node never differs by more than one.
*/
func IsBalancedTree(root *TreeNode) bool {
	if root == nil {
		return true
	}
	result := true

	var isBalancedTree func(node *TreeNode) int
	isBalancedTree = func(node *TreeNode) int {
		if node == nil || !result {
			return 0
		}

		leftHeight := isBalancedTree(node.Left)
		rightHeight := isBalancedTree(node.Right)
		if abs(leftHeight-rightHeight) > 1 {
			result = false
		}

		return 1 + max(leftHeight, rightHeight)
	}

	isBalancedTree(root)
	return result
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
	values := []int{50, 30, 70, 20, 40, 60, 80, 90, 100}
	for _, v := range values {
		root = Insert(root, v)
	}

	fmt.Print("In-Order DFS: ")
	InOrderDFS(root)
	fmt.Println()

	fmt.Print("Is given tree height balanced: ")
	isHbt := IsBalancedTree(root)
	fmt.Println(isHbt)
}

