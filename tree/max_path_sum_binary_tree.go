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
A path in a binary tree is a sequence of nodes where each pair of adjacent nodes in the sequence has an edge connecting them. A node can only appear in the sequence at most once. Note that the path does not need to pass through the root.

The path sum of a path is the sum of the node's values in the path.

Given the root of a binary tree, return the maximum path sum of any non-empty path.

Example1:
Input: root = [1,2,3]
Output: 6
Explanation: The optimal path is 2 -> 1 -> 3 with a path sum of 2 + 1 + 3 = 6.

Example2:
Input: root = [-10,9,20,null,null,15,7]
Output: 42
Explanation: The optimal path is 15 -> 20 -> 7 with a path sum of 15 + 20 + 7 = 42.
*/
func maxPathSum(root *TreeNode) int {
	bestSum := root.Val

	var maxBranchFrom func(node *TreeNode) int
	maxBranchFrom = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		// 1. Get the best straight path coming up from left and right
		left := maxBranchFrom(node.Left)
		right := maxBranchFrom(node.Right)

		// 2. Drop negative branches (better to stop at current node than lose value)
		if left < 0 {
			left = 0
		}
		if right < 0 {
			right = 0
		}

		// 3. Check if arching through this node (left -> node -> right) beats our record
		archSum := node.Val + left + right
		if archSum > bestSum {
			bestSum = archSum
		}

		// 4. Return only ONE side up to the parent (paths can't fork twice)
		return node.Val + max(left, right)
	}

	maxBranchFrom(root)
	return bestSum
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

func main() {
	var root *TreeNode
	values := []int{50, 30, 70, 20, 40, 60, 80}
	for _, v := range values {
		root = Insert(root, v)
	}

	fmt.Print("In-Order DFS: ")
	InOrderDFS(root) // Output: 20 30 40 50 60 70 80
	fmt.Println()

	fmt.Print("Max path sum: ")
	maxSum := maxPathSum(root)
	fmt.Println(maxSum)
}

