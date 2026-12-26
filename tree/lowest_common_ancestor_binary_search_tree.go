package main

import (
	"fmt"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil || p == nil || q == nil {
		return nil
	}

	// This is the redundant condition and can be handled by last statement - return root.
	// can be removed, but kept for ease of understanding of code.
	if p == root || q == root {
		return root
	}
	// if p and q both are less than root value, then check in left subtree
	if p.Val < root.Val && q.Val < root.Val {
		return lowestCommonAncestor(root.Left, p, q)
	}
	// if p and q both are greater than root value, then check in right subtree
	if p.Val > root.Val && q.Val > root.Val {
		return lowestCommonAncestor(root.Right, p, q)
	}

	// if p and q are on different sides, then common ancestor will be root in all cases
	return root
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
	var node1 *TreeNode
	var node2 *TreeNode
	values := []int{3, 4, 5, 1}
	for _, v := range values {
		root = Insert(root, v)
	}
	node1 = Insert(node1, 1)
	node2 = Insert(node2, 5)

	fmt.Print("In-Order DFS tree: ")
	InOrderDFS(root)
	fmt.Println()
	fmt.Print("node1: ")
	InOrderDFS(node1)
	fmt.Println()
	fmt.Print("node2: ")
	InOrderDFS(node2)
	fmt.Println()

	fmt.Print("Lowest Common Ancestor of node1 and node2 is:")
	lca := lowestCommonAncestor(root, node1, node2)
	fmt.Println(lca.Val)
}

