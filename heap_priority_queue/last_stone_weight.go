package main

import (
	"container/heap"
	"fmt"
)

/*
You are given an array of integers stones where stones[i] is the weight of the ith stone.

We are playing a game with the stones. On each turn, we choose the heaviest two stones and smash them together. Suppose the heaviest two stones have weights x and y with x <= y. The result of this smash is:

If x == y, both stones are destroyed, and
If x != y, the stone of weight x is destroyed, and the stone of weight y has new weight y - x.
At the end of the game, there is at most one stone left.

Return the weight of the last remaining stone. If there are no stones left, return 0.


Example 1:

Input: stones = [2,7,4,1,8,1]
Output: 1
Explanation:
We combine 7 and 8 to get 1 so the array converts to [2,4,1,1,1] then,
we combine 2 and 4 to get 2 so the array converts to [2,1,1,1] then,
we combine 2 and 1 to get 1 so the array converts to [1,1,1] then,
we combine 1 and 1 to get 0 so the array converts to [1] then that's the value of the last stone.
Example 2:

Input: stones = [1]
Output: 1
*/

// IntHeap defines a max-heap of integers.
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] > h[j] } // Max-heap condition
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func lastStoneWeight(stones []int) int {
	h := &IntHeap{}
	*h = append(*h, stones...)
	heap.Init(h)

	for h.Len() > 1 {
		fmt.Println(h)

		s1 := heap.Pop(h).(int) // highest stone weight
		s2 := heap.Pop(h).(int) // second highest stone weight

		if s1 == s2 {
			continue
		} else {
			s3 := s1 - s2
			heap.Push(h, s3)
		}
	}

	if h.Len() == 0 {
		return 0
	}
	res := heap.Pop(h)
	return res.(int)
	// return h[0] --- simply we can just return remaining element from h

}

func main() {
	stoneWeights := []int{2, 7, 4, 1, 8, 1}
	fmt.Println("Stone weights:", stoneWeights)
	fmt.Println("Last stone weight", lastStoneWeight(stoneWeights))
}

