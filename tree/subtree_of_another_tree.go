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
Given the roots of two binary trees root and subRoot, return true if there is a subtree of root with the same structure and node values of subRoot and false otherwise.

A subtree of a binary tree tree is a tree that consists of a node in tree and all of this node's descendants. The tree tree could also be considered as a subtree of itself.
*/
func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
	if subRoot == nil {
		return true
	}
	if root == nil {
		return false
	}

	if isSameTree(root, subRoot) {
		return true
	}

	return isSubtree(root.Left, subRoot) || isSubtree(root.Right, subRoot)
}

func isSameTree(p *TreeNode, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}
	if p == nil || q == nil {
		return false
	}
	if p.Val != q.Val {
		return false
	}

	return isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right)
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
	var root1 *TreeNode
	var root2 *TreeNode
	values1 := []int{3, 4, 5, 1}
	values2 := []int{4, 5}
	for _, v := range values1 {
		root1 = Insert(root1, v)
	}
	for _, v := range values2 {
		root2 = Insert(root2, v)
	}

	fmt.Print("In-Order DFS tree1: ")
	InOrderDFS(root1)
	fmt.Println()
	fmt.Print("In-Order DFS tree2: ")
	InOrderDFS(root2)
	fmt.Println()

	fmt.Print("Is tree2 subtree of tree1: ")
	isSub := isSubtree(root1, root2)
	fmt.Println(isSub)
}

