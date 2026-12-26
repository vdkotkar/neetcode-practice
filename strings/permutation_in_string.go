package main

import "fmt"

/*
Given two strings s1 and s2, return true if s2 contains a permutation of s1, or false otherwise.

In other words, return true if one of s1's permutations is the substring of s2.

Example 1:

Input: s1 = "ab", s2 = "eidbaooo"
Output: true
Explanation: s2 contains one permutation of s1 ("ba").
Example 2:

Input: s1 = "ab", s2 = "eidboaoo"
Output: false
*/

func checkPermutationInString(s1 string, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}

	var s1Count, s2Count [26]int

	// Populate initial frequency counts for s1 and the first window of s2
	for i := 0; i < len(s1); i++ {
		s1Count[s1[i]-'a']++
		s2Count[s2[i]-'a']++
	}

	// Check if the initial window matches
	if s1Count == s2Count {
		return true
	}

	// Slide the window across the rest of s2
	for i := len(s1); i < len(s2); i++ {
		// Add the new character entering from the right
		s2Count[s2[i]-'a']++
		// Remove the old character leaving from the left
		s2Count[s2[i-len(s1)]-'a']--

		if s1Count == s2Count {
			return true
		}
	}

	return false
}

func main() {
	str1 := "ab"
	str2 := "eidbaooo"
	fmt.Println(checkPermutationInString(str1, str2))
}
