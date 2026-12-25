package main

import (
	"fmt"
)

/*
You are given a stream of points on the X-Y plane. Design an algorithm that:

Adds new points from the stream into a data structure. Duplicate points are allowed and should be treated as different points.
Given a query point, counts the number of ways to choose three points from the data structure such that the three points and the query point form an axis-aligned square with positive area.
An axis-aligned square is a square whose edges are all the same length and are either parallel or perpendicular to the x-axis and y-axis.

Implement the DetectSquares class:

DetectSquares() Initializes the object with an empty data structure.
void add(int[] point) Adds a new point point = [x, y] to the data structure.
int count(int[] point) Counts the number of ways to form axis-aligned squares with point point = [x, y] as described above.

Input
["DetectSquares", "add", "add", "add", "count", "count", "add", "count"]
[[], [[3, 10]], [[11, 2]], [[3, 2]], [[11, 10]], [[14, 8]], [[11, 2]], [[11, 10]]]
Output
[null, null, null, null, 1, 0, null, 2]

Explanation
DetectSquares detectSquares = new DetectSquares();
detectSquares.add([3, 10]);
detectSquares.add([11, 2]);
detectSquares.add([3, 2]);
detectSquares.count([11, 10]); // return 1. You can choose:
                               //   - The first, second, and third points
detectSquares.count([14, 8]);  // return 0. The query point cannot form a square with any points in the data structure.
detectSquares.add([11, 2]);    // Adding duplicate points is allowed.
detectSquares.count([11, 10]); // return 2. You can choose:
                               //   - The first, second, and third points
                               //   - The first, third, and fourth points
*/

type DetectSquares struct {
	// map of points to its count
	points map[[2]int]int
}

func Constructor() DetectSquares {
	return DetectSquares{
		points: make(map[[2]int]int),
	}
}

func (this *DetectSquares) Add(point []int) {
	p := [2]int{point[0], point[1]}
	this.points[p]++
}

func (this *DetectSquares) Count(point []int) int {
	px, py := point[0], point[1]
	res := 0

	// Iterate over all unique points stored so far as potential diagonal corners
	for pt, count := range this.points {
		x, y := pt[0], pt[1]

		// A valid diagonal corner cannot share the same x or y coordinate (zero area)
		// and must have equal horizontal and vertical distances from the query point.
		if x == px || y == py || abs(x-px) != abs(y-py) {
			continue
		}

		// The other two corners of the axis-aligned square are (x, py) and (px, y).
		// Multiply the frequencies of all three corners to get total square combinations.
		corner1 := [2]int{x, py}
		corner2 := [2]int{px, y}
		res += count * this.points[corner1] * this.points[corner2]
	}

	return res
}

func main() {
	ds := Constructor()

	// Add initial points forming a 1x1 square with query [11, 10]
	ds.Add([]int{3, 10})
	ds.Add([]int{11, 2})
	ds.Add([]int{3, 2})

	fmt.Println("Test 1 (Expected 1):", ds.Count([]int{11, 10}))

	// Missing corner for [14, 8]
	fmt.Println("Test 2 (Expected 0):", ds.Count([]int{14, 8}))

	// Add duplicate point at [11, 2] -> creates 2 valid combinations
	ds.Add([]int{11, 2})
	fmt.Println("Test 3 with duplicate (Expected 2):", ds.Count([]int{11, 10}))

	// Add another duplicate at [3, 2] -> 2 * 2 = 4 valid combinations
	ds.Add([]int{3, 2})
	fmt.Println("Test 4 with two duplicates (Expected 4):", ds.Count([]int{11, 10}))

	// Zero-area check (query point equals an existing corner)
	ds.Add([]int{11, 10})
	fmt.Println("Test 5 zero-area check (Expected 4):", ds.Count([]int{11, 10}))
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

