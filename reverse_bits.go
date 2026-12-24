package main

import (
	"fmt"
)

/*
Reverse bits of a given 32 bits signed integer.

Example 1:
Input: n = 43261596
Output: 964176192
Explanation:
Integer	Binary
43261596	00000010100101000001111010011100
964176192	00111001011110000010100101000000

Example 2:
Input: n = 2147483644
Output: 1073741822
Explanation:
Integer	Binary
2147483644	01111111111111111111111111111100
1073741822	00111111111111111111111111111110
*/

func reverseBits(num int32) int32 {
	var res int32 = 0

	for i := 0; i < 32; i++ {
		// Check if the bit at position i is 1
		if (num & (1 << i)) != 0 {
			// Set the bit at the mirrored position (31 - i)
			res = res | (1 << (31 - i))
		}
	}

	return res
}

func main() {
	var input int32 = 43261596
	fmt.Println(reverseBits(input)) // Output: 964176192
}

