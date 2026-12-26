package main

import (
	"fmt"
	"strconv"
	"strings"
)

/*
Design an algorithm to encode a list of strings to a string. The encoded string is then sent over the network and is decoded back to the original list of strings.

Machine 1 (sender) has the function:

String encode(List<String> strs) {
    // ... your code
    return encoded_string;
}
Machine 2 (receiver) has the function:

List<String> decode(String encoded_string) {
    // ... your code
    return decoded_strs;
}
So Machine 1 does:

String encoded_string = encode(strs);
and Machine 2 does:

List<String> decoded_strs = decode(encoded_string);
decoded_strs in Machine 2 should be the same as the input strs in Machine 1.

Implement the encode and decode methods.
*/

// Encode converts a slice of strings into a single length-prefixed string.
func Encode(strs []string) string {
	var b strings.Builder
	for _, s := range strs {
		b.WriteString(strconv.Itoa(len(s)))
		b.WriteByte('#')
		b.WriteString(s)
	}
	return b.String()
}

// Decode parses the length-prefixed string back into the original slice.
func Decode(s string) []string {
	var res []string
	i := 0

	for i < len(s) {
		// Find the delimiter '#' starting from index i
		j := i
		for s[j] != '#' {
			j++
		}

		// Parse the byte length before '#'
		length, _ := strconv.Atoi(string(s[j-1]))

		// Extract the exact substring of that length
		start := j + 1
		end := start + length
		res = append(res, s[start:end])

		// Advance pointer to the start of the next encoded chunk
		i = end
	}

	return res
}

func main() {
	input := []string{"neet", "code", "love#you", "12#34"}

	encoded := Encode(input)
	fmt.Println("Encoded:", encoded) // 4#neet4#code8#love#you5#12#34

	decoded := Decode(encoded)
	fmt.Printf("Decoded: %v\n", decoded) // ["neet" "code" "love#you" "12#34"]
}

