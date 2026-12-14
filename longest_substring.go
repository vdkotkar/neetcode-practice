package main

import "fmt"

/*
Given a string s, find the length of the longest substring without duplicate characters.

Example 1:

Input: s = "abcabcbb"
Output: 3
Explanation: The answer is "abc", with the length of 3. Note that "bca" and "cab" are also correct answers.
Example 2:

Input: s = "bbbbb"
Output: 1
Explanation: The answer is "b", with the length of 1.
Example 3:

Input: s = "pwwkew"
Output: 3
Explanation: The answer is "wke", with the length of 3.
Notice that the answer must be a substring, "pwke" is a subsequence and not a substring.
*/

func lengthOfLongestSubstring(s string) int {
	// Tracks only the characters currently inside our active window
	inWindow := make(map[byte]bool)

	left := 0
	maxLen := 0

	for right := 0; right < len(s); right++ {
		currentChar := s[right]

		// If currentChar is already in our window, shrink the window from the left
		// until the previous occurrence of currentChar is removed
		for inWindow[currentChar] {
			leftChar := s[left]
			delete(inWindow, leftChar)
			left++
		}

		// Now currentChar is guaranteed not to be in the map—add it
		inWindow[currentChar] = true

		// Update maxLen based on the current valid window size
		currentWindowSize := right - left + 1
		if currentWindowSize > maxLen {
			maxLen = currentWindowSize
		}
	}

	return maxLen
}

func main() {
	str := "abcabcbb"
	fmt.Println(lengthOfLongestSubstring(str))
}

