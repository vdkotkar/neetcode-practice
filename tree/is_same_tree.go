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
Given the roots of two binary trees p and q, write a function to check if they are the same or not.

Two binary trees are considered the same if they are structurally identical, and the nodes have the same value.
*/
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

	isLeftSame := isSameTree(p.Left, q.Left)
	isRightSame := isSameTree(p.Right, q.Right)

	return isLeftSame && isRightSame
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
	values1 := []int{50, 30, 70, 20, 40, 60, 80}
	values2 := []int{50, 30, 70, 20, 40, 60, 80, 90}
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

	fmt.Print("Are given 2 trees same: ")
	isSame := isSameTree(root1, root2)
	fmt.Println(isSame)
}

