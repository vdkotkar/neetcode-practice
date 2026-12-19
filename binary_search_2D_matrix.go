package main

import (
	"fmt"
)

/*
You are given an m x n integer matrix matrix with the following two properties:

Each row is sorted in non-decreasing order.
The first integer of each row is greater than the last integer of the previous row.
Given an integer target, return true if target is in matrix or false otherwise.

You must write a solution in O(log(m * n)) time complexity.

Example 1:

Input: matrix = [[1,3,5,7],[10,11,16,20],[23,30,34,60]], target = 3
Output: true
*/

func binarySearchMatrix(matrix [][]int, target int) bool {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return false
	}
	rows := len(matrix)
	cols := len(matrix[0])
	top := 0
	bottom := rows - 1

	// Binary search to find the row in which target could be there
	rowIndex := -1
	for top <= bottom {
		midRow := top + (bottom-top)/2
		if target >= matrix[midRow][0] && target <= matrix[midRow][cols-1] {
			rowIndex = midRow
			break
		} else if target < matrix[midRow][0] {
			bottom = midRow - 1
		} else if target > matrix[midRow][cols-1] {
			top = midRow + 1
		}
	}

	// If target is outside the range of all rows
	if rowIndex == -1 {
		return false
	}

	// Binary search to find if number is present in the row
	left := 0
	right := cols - 1
	for left <= right {
		mid := left + (right-left)/2
		if target == matrix[rowIndex][mid] {
			return true
		} else if target > matrix[rowIndex][mid] {
			left = mid + 1
		} else if target < matrix[rowIndex][mid] {
			right = mid - 1
		}
	}

	return false

}

func main() {
	matrix := [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}
	fmt.Println(binarySearchMatrix(matrix, 3))
}

