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
Given the root of a binary search tree, and an integer k, return the kth smallest value (1-indexed) of all the values of the nodes in the tree.
*/
func kthSmallestRecursive(root *TreeNode, k int) int {
	count := 0
	result := -1

	var inorder func(node *TreeNode)
	inorder = func(node *TreeNode) {
		if node == nil || count >= k {
			return
		}

		inorder(node.Left)

		count++
		if count == k {
			result = node.Val
			return
		}

		inorder(node.Right)
	}

	inorder(root)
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
	values := []int{10, 12, 14, 8, 6, 7, 5}
	for _, v := range values {
		root = Insert(root, v)
	}

	fmt.Print("In-Order DFS tree: ")
	InOrderDFS(root)
	fmt.Println()

	fmt.Print("Kth smallest element:")
	kthSmall := kthSmallestRecursive(root, 2)
	fmt.Println(kthSmall)
}

