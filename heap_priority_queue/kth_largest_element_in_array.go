package main

import (
	"container/heap"
	"fmt"
	//"slices"
)

/*
You are given an array of strings nums and an integer k. Each string in nums represents an integer without leading zeros.

Return the string that represents the kth largest integer in nums.

Note: Duplicate numbers should be counted distinctly. For example, if nums is ["1","2","2"], "2" is the first largest integer, "2" is the second-largest integer, and "1" is the third-largest integer.

Example 1:
Input: nums = ["3","6","7","10"], k = 4
Output: "3"
Explanation:
The numbers in nums sorted in non-decreasing order are ["3","6","7","10"].
The 4th largest integer in nums is "3".

Example 2:
Input: nums = ["2","21","12","1"], k = 3
Output: "2"
Explanation:
The numbers in nums sorted in non-decreasing order are ["1","2","12","21"].
The 3rd largest integer in nums is "2".

Example 3:
Input: nums = ["0","0"], k = 2
Output: "0"
Explanation:
The numbers in nums sorted in non-decreasing order are ["0","0"].
The 2nd largest integer in nums is "0".
*/

// Simple solution would be to use sorting.
/*
func findKthLargestMaxHeap(nums []int, k int) int {
	slices.Sort(nums)
	return nums[len(nums)-k]
}*/

type maxHeap []int

func (h maxHeap) Len() int           { return len(h) }
func (h maxHeap) Less(i, j int) bool { return h[i] > h[j] } // Max-heap condition
func (h maxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *maxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func findKthLargestMaxHeap(nums []int, k int) int {
	h := &maxHeap{}
	*h = append(*h, nums...)
	heap.Init(h) // O(n) heapify in place

	for i := 0; i < k-1; i++ {
		heap.Pop(h) // Pop the top k-1 largest elements
	}

	return heap.Pop(h).(int) // The kth element is now at the root
}

func main() {
	fmt.Println(findKthLargestMaxHeap([]int{3, 2, 1, 5, 6, 4}, 2)) // Output: 5
}

