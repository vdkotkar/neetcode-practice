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
Given a binary tree root, a node X in the tree is named good if in the path from root to X there are no nodes with a value greater than X.

Return the number of good nodes in the binary tree.
*/
func goodNodes(root *TreeNode) int {
	if root == nil {
		return 0
	}
	
	count := 0
	var internalGoodNodes func(root *TreeNode, max int)
	internalGoodNodes = func(root *TreeNode, max int) {
		if root == nil {
			return
		}
		if root.Val >= max {
			max = root.Val
			count++
		}
		internalGoodNodes(root.Left, max)
		internalGoodNodes(root.Right, max)
	}

	internalGoodNodes(root, root.Val)
	return count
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

	fmt.Print("Good nodes in the tree:")
	cnt := goodNodes(root)
	fmt.Println(cnt)
}

