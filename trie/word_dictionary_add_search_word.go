package main

import (
	"fmt"
)

/*
Design a data structure that supports adding new words and finding if a string matches any previously added string.

Implement the WordDictionary class:

WordDictionary() Initializes the object.
void addWord(word) Adds word to the data structure, it can be matched later.
bool search(word) Returns true if there is any string in the data structure that matches word or false otherwise. word may contain dots '.' where dots can be matched with any letter.

Example:

Input
["WordDictionary","addWord","addWord","addWord","search","search","search","search"]
[[],["bad"],["dad"],["mad"],["pad"],["bad"],[".ad"],["b.."]]
Output
[null,null,null,null,false,true,true,true]

Explanation
WordDictionary wordDictionary = new WordDictionary();
wordDictionary.addWord("bad");
wordDictionary.addWord("dad");
wordDictionary.addWord("mad");
wordDictionary.search("pad"); // return False
wordDictionary.search("bad"); // return True
wordDictionary.search(".ad"); // return True
wordDictionary.search("b.."); // return True
*/

type TrieNode struct {
	children [26]*TrieNode
	isEnd    bool
}

type Trie struct {
	root *TrieNode
}

func Constructor() Trie {
	return Trie{
		root: &TrieNode{},
	}
}

// AddWord adds a word into the trie.
func (t *Trie) AddWord(word string) {
	curr := t.root
	for i := 0; i < len(word); i++ {
		idx := word[i] - 'a'
		if curr.children[idx] == nil {
			curr.children[idx] = &TrieNode{}
		}
		curr = curr.children[idx]
	}
	curr.isEnd = true
}

// Search returns true if the exact word (based on wildcard character) is in the trie.
func (t *Trie) Search(word string) bool {

	var dfs func(word string, idx int, curr *TrieNode) bool
	dfs = func(word string, idx int, curr *TrieNode) bool {
		if curr == nil {
			return false
		}
		if idx == len(word) {
			return curr.isEnd
		}

		c := word[idx]
		// Wildcard case: try every non-nil child path
		if c == '.' {
			for _, child := range curr.children {
				if child != nil && dfs(word, idx+1, child) {
					return true
				}
			}
			return false
		}
		index := c - 'a'
		return dfs(word, idx+1, curr.children[index])
	}

	return dfs(word, 0, t.root)
}

func main() {
	trie := Constructor()
	trie.AddWord("bad")
	trie.AddWord("dad")
	trie.AddWord("mad")
	fmt.Println(trie.Search("bad")) // true
	fmt.Println(trie.Search("pad")) // false
	fmt.Println(trie.Search(".ad")) // true
	fmt.Println(trie.Search("b..")) // true
}

