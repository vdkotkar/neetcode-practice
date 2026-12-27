package main

import (
	"fmt"
	"slices"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
Given two integer arrays preorder and inorder where preorder is the preorder traversal of a binary tree and inorder is the inorder traversal of the same tree, construct and return the binary tree.

Example 1:
Input: preorder = [3,9,20,15,7], inorder = [9,3,15,20,7]
Output: [3,9,20,null,null,15,7]

Example 2:
Input: preorder = [-1], inorder = [-1]
Output: [-1]
*/
func buildTree(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}

	rootval := preorder[0]
	root := &TreeNode{
		Val: rootval,
	}
	preorder = preorder[1:]

	// Find elements that should go to left of root and to right of root
	// Find position of root in inorder slice, elements left to it should go to left and elements right to it should go to right of root

	// Use linear search to find the index
	idx := slices.Index(inorder, rootval)
	if idx == -1 {
		fmt.Println("root not found in inorder list")
		return nil
	}

	root.Left = buildTree(preorder[:idx], inorder[:idx])
	root.Right = buildTree(preorder[idx:], inorder[idx+1:])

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
	preorder := []int{3, 9, 20, 15, 7}
	inorder := []int{9, 3, 15, 20, 7}

	root = buildTree(preorder, inorder)

	fmt.Print("In-Order DFS tree: ")
	InOrderDFS(root)
	fmt.Println()
}

