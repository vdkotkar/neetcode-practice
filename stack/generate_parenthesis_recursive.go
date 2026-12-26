package main

import "fmt"

/*
Given n pairs of parentheses, write a function to generate all combinations of well-formed parentheses.

Example 1:

Input: n = 3
Output: ["((()))","(()())","(())()","()(())","()()()"]
Example 2:

Input: n = 1
Output: ["()"]
*/

func generateParenthesis(n int) []string {
	var result []string
	// Pre-allocate a byte slice of length 2*n to avoid repeated string allocations
	path := make([]byte, 2*n)

	var backtrack func(index, openCount, closeCount int)
	backtrack = func(index, openCount, closeCount int) {
		// Base case: path is completely filled with n pairs
		if index == 2*n {
			result = append(result, string(path))
			return
		}

		// Add '(' if we haven't used all n opening parentheses
		if openCount < n {
			path[index] = '('
			backtrack(index+1, openCount+1, closeCount)
		}

		// Add ')' only if there are unclosed opening parentheses
		if closeCount < openCount {
			path[index] = ')'
			backtrack(index+1, openCount, closeCount+1)
		}
	}

	backtrack(0, 0, 0)
	return result
}

func main() {
	fmt.Println(generateParenthesis(3))
	// Output: [((())) (()()) (())() ()(()) ()()()]
}

