package main

import (
	"fmt"
	"strings"
)

/*
A phrase is a palindrome if, after converting all uppercase letters into lowercase letters and removing all non-alphanumeric characters, it reads the same forward and backward. Alphanumeric characters include letters and numbers.

Given a string s, return true if it is a palindrome, or false otherwise.

Example 1:

Input: s = "A man, a plan, a canal: Panama"
Output: true
Explanation: "amanaplanacanalpanama" is a palindrome.
Example 2:

Input: s = "race a car"
Output: false
Explanation: "raceacar" is not a palindrome.
Example 3:

Input: s = " "
Output: true
Explanation: s is an empty string "" after removing non-alphanumeric characters.
Since an empty string reads the same forward and backward, it is a palindrome.
*/

func isPalindrome(s string) bool {
	l := 0
	r := len(s) - 1

	for l < r {
		// Skip non-alphanumeric characters from the left
		for l < r && !isAlphanumeric(s[l]) {
			l++
		}
		// Skip non-alphanumeric characters from the right
		for l < r && !isAlphanumeric(s[r]) {
			r--
		}

		// Compare characters in lowercase
		//if toLower(s[l]) != toLower(s[r]) {
		if strings.ToLower(string(s[l])) != strings.ToLower(string(s[r])) {
			return false
		}

		l++
		r--
	}

	return true
}

func isAlphanumeric(c byte) bool {
	/*return (c >= 'a' && c <= 'z') ||
	(c >= 'A' && c <= 'Z') ||
	(c >= '0' && c <= '9')*/
	return (c-'a' >= 0 && c-'a' < 26) ||
		(c-'A' >= 0 && c-'A' < 26) ||
		(c-'0' >= 0 && c-'0' <= 9)
}

/*func toLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}*/

func main() {
	fmt.Println(isPalindrome("A man, a plan, a canal: Panama")) // true
	fmt.Println(isPalindrome("race a car"))                     // false
}

