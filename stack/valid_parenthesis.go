package main

import (
	"fmt"
)

/*
Given a string s containing just the characters '(', ')', '{', '}', '[' and ']', determine if the input string is valid.

An input string is valid if:

Open brackets must be closed by the same type of brackets.
Open brackets must be closed in the correct order.
Every close bracket has a corresponding open bracket of the same type.

Example 1:

Input: s = "()"
Output: true

Example 2:

Input: s = "()[]{}"
Output: true

Example 3:

Input: s = "(]"
Output: false

Example 4:

Input: s = "([])"
Output: true

Example 5:

Input: s = "([)]"
Output: false
*/

func isValidParenthesis(parenthesis string) bool {
	mapPar := make(map[byte]byte)
	mapPar['}'] = '{'
	mapPar[']'] = '['
	mapPar[')'] = '('

	stack := make([]byte, 0, len(parenthesis))
	for i := 0; i < len(parenthesis); i++ {
		if val, ok := mapPar[parenthesis[i]]; ok {
			lastIndex := len(stack) - 1
			if len(stack) == 0 || stack[lastIndex] != val {
				return false
			} else {
				//fmt.Println("Popping from stack", parenthesis[i])
				// pop the value from stack
				stack = stack[:lastIndex]
				continue
			}
		}

		// Push element to the stack
		//fmt.Println("pushing to stack", parenthesis[i])
		stack = append(stack, parenthesis[i])
	}

	// If all elements are popped from the stack, then it is a valid parenthesis
	if len(stack) == 0 {
		return true
	}
	return false
}

func main() {
	//parenthesis := "{([])}"
	parenthesis := "()]"
	fmt.Println(isValidParenthesis(parenthesis))
}

