package main

import (
	"fmt"
	"math"
)

/*
Koko loves to eat bananas. There are n piles of bananas, the ith pile has piles[i] bananas. The guards have gone and will come back in h hours.

Koko can decide her bananas-per-hour eating speed of k. Each hour, she chooses some pile of bananas and eats k bananas from that pile. If the pile has less than k bananas, she eats all of them instead and will not eat any more bananas during this hour.

Koko likes to eat slowly but still wants to finish eating all the bananas before the guards return.

Return the minimum integer k such that she can eat all the bananas within h hours.

Example 1:

Input: piles = [3,6,7,11], h = 8
Output: 4
Explanation:
At a speed of 4 bananas per hour, Koko takes 1, 2, 2, and 3 hours to finish the respective piles, totaling 8 hours.

Example 2:
Input: piles = [30,11,23,4,20], h = 5
Output: 30
Explanation:
Koko must finish each pile in exactly 1 hour, so her minimum eating speed must be 30 bananas per hour.

Example 3:
Input: piles = [30,11,23,4,20], h = 6
Output: 23
Explanation:
At a speed of 23 bananas per hour, Koko takes 2 hours for the first pile and 1 hour for each remaining pile, totaling 6 hours.
*/

func minEatingSpeed(piles []int, h int) int {
	maxPile := 0
	for _, pile := range piles {
		if pile > maxPile {
			maxPile = pile
		}
	}
	left, right := 1, maxPile

	result := right

	for left <= right {
		mid := left + (right-left)/2

		hours := 0
		for _, pile := range piles {
			hours += int(math.Ceil(float64(pile) / float64(mid)))
		}

		if hours <= h {
			result = mid    // Found a valid speed; save it
			right = mid - 1 // Try to find a slower valid speed
		} else {
			left = mid + 1 // Too slow; need a faster speed
		}
	}

	return result
}

func main() {
	tests := []struct {
		piles    []int
		h        int
		expected int
	}{
		{piles: []int{3, 6, 7, 11}, h: 8, expected: 4},
		{piles: []int{30, 11, 23, 4, 20}, h: 5, expected: 30},
		{piles: []int{30, 11, 23, 4, 20}, h: 6, expected: 23},
	}

	for i, tc := range tests {
		got := minEatingSpeed(tc.piles, tc.h)
		fmt.Printf("Test %d: piles=%v, h=%d -> got=%d (expected=%d)\n",
			i+1, tc.piles, tc.h, got, tc.expected)
	}
}

