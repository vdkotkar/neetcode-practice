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
Given the root of a binary tree, determine if it is a valid binary search tree (BST).

A valid BST is defined as follows:

The left subtree of a node contains only nodes with keys strictly less than the node's key.
The right subtree of a node contains only nodes with keys strictly greater than the node's key.
Both the left and right subtrees must also be binary search trees.
*/
func isValidBST(root *TreeNode) bool {
	var vals []int

	// inroder traversal of tree will give values strictly in increasing order
	var inorder func(node *TreeNode)
	inorder = func(node *TreeNode) {
		if node == nil {
			return
		}
		inorder(node.Left)
		vals = append(vals, node.Val)
		inorder(node.Right)
	}

	inorder(root)

	// Check if strictly increasing (no duplicates allowed)
	for i := 1; i < len(vals); i++ {
		if vals[i] <= vals[i-1] {
			return false
		}
	}

	return true
}

// We can use another way (to avoid extra sapce used for storing vals in slice) with same logic that
// inorder traversal will traverse elements in strictly increasing order.
// We can keep pointer for prev element in each recursive call and check node value with prev node value.
/*
func isValidBST(root *TreeNode) bool {
	var prev *TreeNode

	var inorder func(node *TreeNode) bool
	inorder = func(node *TreeNode) bool {
		if node == nil {
			return true
		}

		// 1. Traverse Left
		if !inorder(node.Left) {
			return false
		}

		// 2. Process Current Node (must be strictly greater than previous)
		if prev != nil && node.Val <= prev.Val {
			return false
		}
		prev = node

		// 3. Traverse Right
		return inorder(node.Right)
	}

	return inorder(root)
}
*/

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

	fmt.Print("Is valid binary search tree:")
	isValid := isValidBST(root)
	fmt.Println(isValid)
}

