package main

import "fmt"

/*
Implement pow(x, n), which calculates x raised to the power n (i.e., xn).

Example 1:
Input: x = 2.00000, n = 10
Output: 1024.00000

Example 2:
Input: x = 2.10000, n = 3
Output: 9.26100

Example 3:
Input: x = 2.00000, n = -2
Output: 0.25000
Explanation: 2-2 = 1/22 = 1/4 = 0.25
*/
// Recursive function
/*
func myPow(x float64, n int) float64 {
	var helper func(x float64, n int) float64
	helper = func(x float64, n int) float64 {
		if x == 0 {
			return 0
		}
		if n == 0 {
			return 1
		}

		res := helper(x, n/2)
		if n%2 == 1 {
			return x * res * res
		}
		return res * res
	}

	res := helper(x, abs(n))
	if n < 0 {
		return 1 / res
	}
	return res
}
*/

func myPow(x float64, n int) float64 {
	res := 1.0
	exp := abs(n)
	for exp > 0 {
		if exp%2 == 1 {
			res = res * x
		}
		x = x * x
		exp /= 2
	}

	if n < 0 {
		return 1 / res
	}
	return res
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func main() {
	x, n := 2.0, 3
	fmt.Println(x, n, myPow(x, n))
}

