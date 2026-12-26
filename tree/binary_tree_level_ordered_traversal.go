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
Given the root of a binary tree, return the level order traversal of its nodes' values. (i.e., from left to right, level by level).
*/
func levelOrder(root *TreeNode) [][]int {
	bfs := make([][]int, 0)
	if root == nil {
		return bfs
	}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		qLen := len(queue)
		val := make([]int, 0, qLen)
		for i := 0; i < qLen; i++ {
			// pop element from queue
			node := queue[0]
			queue = queue[1:]
			val = append(val, node.Val)
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}

		bfs = append(bfs, val)
	}

	return bfs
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
	values := []int{3, 4, 5, 1}
	for _, v := range values {
		root = Insert(root, v)
	}

	fmt.Print("In-Order DFS tree: ")
	InOrderDFS(root)
	fmt.Println()

	fmt.Print("Level ordered BFS tree:")
	bfs := levelOrder(root)
	fmt.Println(bfs)
}

