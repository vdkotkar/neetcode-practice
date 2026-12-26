package main

import (
	"fmt"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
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

/*
// InsertIterative adds a new value to the BST without recursion and returns the updated root.
func InsertIterative(root *TreeNode, val int) *TreeNode {
	newNode := &TreeNode{Val: val}
	if root == nil {
		return newNode
	}

	curr := root
	for {
		if val < curr.Val {
			if curr.Left == nil {
				curr.Left = newNode
				break
			}
			curr = curr.Left
		} else if val > curr.Val {
			if curr.Right == nil {
				curr.Right = newNode
				break
			}
			curr = curr.Right
		} else {
			// Value already exists; ignore duplicates
			break
		}
	}

	return root
}
*/

// Search checks if a value exists in the BST.
func Search(root *TreeNode, val int) bool {
	if root == nil {
		return false
	}
	if root.Val == val {
		return true
	}
	if val < root.Val {
		return Search(root.Left, val)
	}
	return Search(root.Right, val)
}

// Delete removes a value from the BST and returns the updated root.
func Delete(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}

	if val < root.Val {
		root.Left = Delete(root.Left, val)
	} else if val > root.Val {
		root.Right = Delete(root.Right, val)
	} else {
		// Case 1 & 2: Leaf node or single child
		if root.Left == nil {
			return root.Right
		}
		if root.Right == nil {
			return root.Left
		}

		// Case 3: Two children -> replace with in-order successor (min of right subtree)
		minNode := findMin(root.Right)
		root.Val = minNode.Val
		root.Right = Delete(root.Right, minNode.Val)
	}

	return root
}

func findMin(root *TreeNode) *TreeNode {
	curr := root
	for curr.Left != nil {
		curr = curr.Left
	}
	return curr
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

// PreOrderDFS prints values in order (Root -> Left -> Right).
func PreOrderDFS(root *TreeNode) {
	if root == nil {
		return
	}
	fmt.Printf("%d ", root.Val)
	PreOrderDFS(root.Left)
	PreOrderDFS(root.Right)
}

// PostOrderDFS prints values in order (Left -> Right -> Root).
func PostOrderDFS(root *TreeNode) {
	if root == nil {
		return
	}
	PostOrderDFS(root.Left)
	PostOrderDFS(root.Right)
	fmt.Printf("%d ", root.Val)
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
	fmt.Print("Pre-Order DFS: ")
	PreOrderDFS(root) // Output: 50 30 20 40 70 60 80
	fmt.Println()
	fmt.Print("Post-Order DFS: ")
	PostOrderDFS(root) // Output: 20 40 30 60 80 70 50
	fmt.Println()

	//fmt.Println("Level-Order BFS:", LevelOrderBFS(root)) // Output: [[50] [30 70] [20 40 60 80]]
	fmt.Println("Search 40:", Search(root, 40)) // Output: true
	fmt.Println("Search 99:", Search(root, 99)) // Output: false

	root = Delete(root, 50) // Delete root with two children
	fmt.Print("After deleting 50: ")
	InOrderDFS(root) // Output: 20 30 40 60 70 80
	fmt.Println()
	root = Delete(root, 40)
	fmt.Print("After deleting 40: ")
	InOrderDFS(root) // Output: 20 30 60 70 80
	fmt.Println()
}

