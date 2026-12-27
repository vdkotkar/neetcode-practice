package main

import (
	"fmt"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
Serialization is the process of converting a data structure or object into a sequence of bits so that it can be stored in a file or memory buffer, or transmitted across a network connection link to be reconstructed later in the same or another computer environment.

Design an algorithm to serialize and deserialize a binary tree. There is no restriction on how your serialization/deserialization algorithm should work. You just need to ensure that a binary tree can be serialized to a string and this string can be deserialized to the original tree structure.

Clarification: The input/output format is the same as how LeetCode serializes a binary tree. You do not necessarily need to follow this format, so please be creative and come up with different approaches yourself.
*/

// Serializes a tree to a single string.
func serialize(root *TreeNode) string {
	str := ""
	// Create a pre order traversal of tree, add N for nil elements
	var dfs func(root *TreeNode)
	dfs = func(root *TreeNode) {
		if root == nil {
			str += "N,"
			return
		}

		str += strconv.Itoa(root.Val)
		str += ","

		dfs(root.Left)
		dfs(root.Right)
	}

	dfs(root)
	return str
}

// Deserializes your encoded data to tree.
func deserialize(data string) *TreeNode {
	vals := strings.Split(data, ",")
	idx := 0

	var dfs func() *TreeNode
	dfs = func() *TreeNode {
		if vals[idx] == "N" {
			idx++
			return nil
		}

		val, _ := strconv.Atoi(vals[idx])
		node := &TreeNode{Val: val}
		idx++

		node.Left = dfs()
		node.Right = dfs()

		return node
	}

	return dfs()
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

	fmt.Print("In-Order DFS original tree: ")
	InOrderDFS(root) // Output: 20 30 40 50 60 70 80
	fmt.Println()

	ser := serialize(root)
	fmt.Println(ser)
	root2 := deserialize(ser)
	fmt.Print("In-Order DFS of deserialized tree: ")
	InOrderDFS(root2) // Output: 20 30 40 50 60 70 80
	fmt.Println()
}

