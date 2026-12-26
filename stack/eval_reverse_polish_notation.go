package main

import (
	"fmt"
	"strconv"
)

/*
You are given an array of strings tokens that represents an arithmetic expression in a Reverse Polish Notation.

Evaluate the expression. Return an integer that represents the value of the expression.

Note that:

The valid operators are '+', '-', '*', and '/'.
Each operand may be an integer or another expression.
The division between two integers always truncates toward zero.
There will not be any division by zero.
The input represents a valid arithmetic expression in a reverse polish notation.
The answer and all the intermediate calculations can be represented in a 32-bit integer.

Example 1:

Input: tokens = ["2","1","+","3","*"]
Output: 9
Explanation: ((2 + 1) * 3) = 9
Example 2:

Input: tokens = ["4","13","5","/","+"]
Output: 6
Explanation: (4 + (13 / 5)) = 6
Example 3:

Input: tokens = ["10","6","9","3","+","-11","*","/","*","17","+","5","+"]
Output: 22
Explanation: ((10 * (6 / ((9 + 3) * -11))) + 17) + 5
= ((10 * (6 / (12 * -11))) + 17) + 5
= ((10 * (6 / -132)) + 17) + 5
= ((10 * 0) + 17) + 5
= (0 + 17) + 5
= 17 + 5
= 22
*/

type Stack struct {
	stack []int
}

func NewStack(capHint int) Stack {
	return Stack{
		stack: make([]int, 0, capHint),
	}
}

func (s *Stack) Push(val int) {
	s.stack = append(s.stack, val)
}

func (s *Stack) Pop() int {
	if len(s.stack) == 0 {
		return 0
	}
	top := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]
	return top
}

func (s *Stack) Top() int {
	if len(s.stack) == 0 {
		return 0
	}
	return s.stack[len(s.stack)-1]
}

func evalRPN(tokens []string) int {
	if len(tokens) == 0 {
		return 0
	}

	s := NewStack(len(tokens))

	for _, token := range tokens {
		switch token {
		case "+", "-", "*", "/":
			token2 := s.Pop()
			token1 := s.Pop()

			switch token {
			case "+":
				s.Push(token1 + token2)
			case "-":
				s.Push(token1 - token2)
			case "*":
				s.Push(token1 * token2)
			case "/":
				s.Push(token1 / token2)
			}
		default:
			val, _ := strconv.Atoi(token)
			s.Push(val)
		}
	}

	return s.Top()
}

func main() {
	//tokens := []string{"2", "1", "+", "3", "*"}
	tokens := []string{"10","6","9","3","+","-11","*","/","*","17","+","5","+"}
	fmt.Println(evalRPN(tokens))
}
