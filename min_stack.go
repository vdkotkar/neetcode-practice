package main

import "fmt"

/*
Design a stack that supports push, pop, top, and retrieving the minimum element in constant time.

Implement the MinStack class:

MinStack() initializes the stack object.
void push(int value) pushes the element value onto the stack.
void pop() removes the element on the top of the stack.
int top() gets the top element of the stack.
int getMin() retrieves the minimum element in the stack.
You must implement a solution with O(1) time complexity for each function.

Example 1:

Input
["MinStack","push","push","push","getMin","pop","top","getMin"]
[[],[-2],[0],[-3],[],[],[],[]]

Output
[null,null,null,null,-3,null,0,-2]

Explanation
MinStack minStack = new MinStack();
minStack.push(-2);
minStack.push(0);
minStack.push(-3);
minStack.getMin(); // return -3
minStack.pop();
minStack.top();    // return 0
minStack.getMin(); // return -2
*/

type MinStack struct {
	stack    []int
	minStack []int
}

func NewStack() MinStack {
	return MinStack{
		stack:    []int{},
		minStack: []int{},
	}
}

func (s *MinStack) Push(val int) {
	s.stack = append(s.stack, val)

	// Always push the minimum so far onto minStack
	if len(s.minStack) == 0 {
		s.minStack = append(s.minStack, val)
	} else {
		s.minStack = append(s.minStack, min(val, s.minStack[len(s.minStack)-1]))
	}
}

func (s *MinStack) Pop() {
	if len(s.stack) == 0 {
		return
	}

	// Simply pop from both slices in lockstep
	s.stack = s.stack[:len(s.stack)-1]
	s.minStack = s.minStack[:len(s.minStack)-1]
}

func (s *MinStack) Top() int {
	return s.stack[len(s.stack)-1]
}

func (s *MinStack) GetMin() int {
	return s.minStack[len(s.minStack)-1]
}

func main() {
	minStack := NewStack()
	minStack.Push(-2)
	minStack.Push(0)
	minStack.Push(-3)
	fmt.Println("Min:", minStack.GetMin()) // Output: -3
	minStack.Pop()
	fmt.Println("Top:", minStack.Top())    // Output: 0
	fmt.Println("Min:", minStack.GetMin()) // Output: -2
}

