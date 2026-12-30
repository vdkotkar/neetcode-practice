package main

import (
	"container/heap"
	"fmt"
)

/*
The median is the middle value in an ordered integer list. If the size of the list is even, there is no middle value, and the median is the mean of the two middle values.

For example, for arr = [2,3,4], the median is 3.
For example, for arr = [2,3], the median is (2 + 3) / 2 = 2.5.
Implement the MedianFinder class:

MedianFinder() initializes the MedianFinder object.
void addNum(int num) adds the integer num from the data stream to the data structure.
double findMedian() returns the median of all elements so far. Answers within 10-5 of the actual answer will be accepted.

Example 1:

Input
["MedianFinder", "addNum", "addNum", "findMedian", "addNum", "findMedian"]
[[], [1], [2], [], [3], []]
Output
[null, null, null, 1.5, null, 2.0]

Explanation
MedianFinder medianFinder = new MedianFinder();
medianFinder.addNum(1);    // arr = [1]
medianFinder.addNum(2);    // arr = [1, 2]
medianFinder.findMedian(); // return 1.5 (i.e., (1 + 2) / 2)
medianFinder.addNum(3);    // arr[1, 2, 3]
medianFinder.findMedian(); // return 2.0
*/

// MinHeap implements heap.Interface for a min-heap of ints.
type MinHeap []int

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// MaxHeap implements heap.Interface for a max-heap of ints.
type MaxHeap []int

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MaxHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

type MedianFinder struct {
	small *MaxHeap // Stores the smaller half of numbers
	large *MinHeap // Stores the larger half of numbers
}

func Constructor() MedianFinder {
	s := &MaxHeap{}
	heap.Init(s)
	l := &MinHeap{}
	heap.Init(l)
	return MedianFinder{small: s, large: l}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (mf *MedianFinder) AddNum(num int) {
	heap.Push(mf.small, num)

	if mf.small.Len() > 0 && mf.large.Len() > 0 && (*mf.small)[0] > (*mf.large)[0] {
		val := heap.Pop(mf.small).(int)
		heap.Push(mf.large, val)
	}

	if abs(mf.small.Len()-mf.large.Len()) > 1 {
		if mf.small.Len() > mf.large.Len() {
			val := heap.Pop(mf.small).(int)
			heap.Push(mf.large, val)
		} else {
			val := heap.Pop(mf.large).(int)
			heap.Push(mf.small, val)
		}
	}
}

func (mf *MedianFinder) FindMedian() float64 {
	if mf.small.Len() > mf.large.Len() {
		return float64((*mf.small)[0])
	} else if mf.small.Len() < mf.large.Len() {
		return float64((*mf.large)[0])
	}

	return float64((*mf.small)[0]+(*mf.large)[0]) / 2.0
}

func main() {
	mf := Constructor()
	mf.AddNum(1)
	mf.AddNum(2)
	fmt.Println(mf.FindMedian()) // Output: 1.5
	mf.AddNum(3)
	fmt.Println(mf.FindMedian()) // Output: 2
}

