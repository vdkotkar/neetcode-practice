package main

import (
	"container/heap"
	"fmt"
)

/*
Given an array of points where points[i] = [xi, yi] represents a point on the X-Y plane and an integer k, return the k closest points to the origin (0, 0).

The distance between two points on the X-Y plane is the Euclidean distance (i.e., √(x1 - x2)2 + (y1 - y2)2).

You may return the answer in any order. The answer is guaranteed to be unique (except for the order that it is in).

Example 1:
Input: points = [[1,3],[-2,2]], k = 1
Output: [[-2,2]]
Explanation:
The distance between (1, 3) and the origin is sqrt(10).
The distance between (-2, 2) and the origin is sqrt(8).
Since sqrt(8) < sqrt(10), (-2, 2) is closer to the origin.
We only want the closest k = 1 points from the origin, so the answer is just [[-2,2]].

Example 2:
Input: points = [[3,3],[5,-1],[-2,4]], k = 2
Output: [[3,3],[-2,4]]
Explanation: The answer [[-2,4],[3,3]] would also be accepted.
*/

// Simple solution would be to calculate distance for each point (x^2 + y^2), there is no need to take squareroot,
// as it will not change the result. And then sort it based on these values and return first k elements.
// Time complexity will be O(nlogn).
/*
func kClosestSort(points [][]int, k int) [][]int {
	slices.SortFunc(points, func(a, b []int) int {
		distA := a[0]*a[0] + a[1]*a[1]
		distB := b[0]*b[0] + b[1]*b[1]
		return cmp.Compare(distA, distB)
	})
	return points[:k]
}
*/

// We can use min heap solution to improve the time complexity to O(klogn)

// points defines a min-heap based on distance
type point struct {
	coord []int
	dist  int
}

type minHeap []point

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].dist < h[j].dist } // Min-heap condition
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(point))
}

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func kClosestSort(points [][]int, k int) [][]int {
	pointStruct := []point{}
	for _, pt := range points {
		dist := pt[0]*pt[0] + pt[1]*pt[1]
		pnt := point{
			coord: pt,
			dist:  dist,
		}
		pointStruct = append(pointStruct, pnt)
	}

	h := &minHeap{}
	*h = append(*h, pointStruct...)
	heap.Init(h)

	res := [][]int{}
	// Add first k elements to the result
	for j := 0; j < k; j++ {
		val := heap.Pop(h)
		coord := val.(point).coord
		res = append(res, coord)
	}

	return res
}

func main() {
	// Test Case 1: Expected [[-2, 2]]
	points1 := [][]int{{1, 3}, {-2, 2}}
	k1 := 1
	fmt.Printf("Test 1: points=%v, k=%d -> %v\n", points1, k1, kClosestSort(points1, k1))

	// Test Case 2: Expected [[3, 3], [-2, 4]] (in any order)
	points2 := [][]int{{3, 3}, {5, -1}, {-2, 4}}
	k2 := 2
	fmt.Printf("Test 2: points=%v, k=%d -> %v\n", points2, k2, kClosestSort(points2, k2))

	// Test Case 3: Tie-breaker distances
	points3 := [][]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}, {2, 2}}
	k3 := 3
	fmt.Printf("Test 3: points=%v, k=%d -> %v\n", points3, k3, kClosestSort(points3, k3))
}

