package main

import "fmt"

/*
Design a data structure that follows the constraints of a Least Recently Used (LRU) cache.

Implement the LRUCache class:

LRUCache(int capacity) Initialize the LRU cache with positive size capacity.
int get(int key) Return the value of the key if the key exists, otherwise return -1.
void put(int key, int value) Update the value of the key if the key exists. Otherwise, add the key-value pair to the cache. If the number of keys exceeds the capacity from this operation, evict the least recently used key.
The functions get and put must each run in O(1) average time complexity. 

Example 1:

Input
["LRUCache", "put", "put", "get", "put", "get", "put", "get", "get", "get"]
[[2], [1, 1], [2, 2], [1], [3, 3], [2], [4, 4], [1], [3], [4]]
Output
[null, null, null, 1, null, -1, null, -1, 3, 4]

Explanation
LRUCache lRUCache = new LRUCache(2);
lRUCache.put(1, 1); // cache is {1=1}
lRUCache.put(2, 2); // cache is {1=1, 2=2}
lRUCache.get(1);    // return 1
lRUCache.put(3, 3); // LRU key was 2, evicts key 2, cache is {1=1, 3=3}
lRUCache.get(2);    // returns -1 (not found)
lRUCache.put(4, 4); // LRU key was 1, evicts key 1, cache is {4=4, 3=3}
lRUCache.get(1);    // return -1 (not found)
lRUCache.get(3);    // return 3
lRUCache.get(4);    // return 4
*/

type Node struct {
	key, val   int
	prev, next *Node
}

type LRUCache struct {
	capacity   int
	cache      map[int]*Node
	head, tail *Node
}

func Constructor(capacity int) LRUCache {
	head := &Node{}
	tail := &Node{}
	head.next = tail
	tail.prev = head

	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node, capacity),
		head:     head,
		tail:     tail,
	}
}

func (this *LRUCache) removeNode(node *Node) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (this *LRUCache) addToFront(node *Node) {
	node.next = this.head.next
	node.prev = this.head
	this.head.next.prev = node
	this.head.next = node
}

func (this *LRUCache) Get(key int) int {
	value := -1
	if node, ok := this.cache[key]; ok {
		value = node.val
		// Since this node is visited, remove it from its position and move it to front
		this.removeNode(node)
		this.addToFront(node)
	}

	return value
}

func (this *LRUCache) Put(key int, value int) {
	if node, ok := this.cache[key]; ok {
		node.val = value
		// Since this node is visited, remove it from its position and move it to front
		this.removeNode(node)
		this.addToFront(node)
		return
	}

	// If LRU cache capacity is full, remove the least recently used node from tail
	if this.capacity == len(this.cache) {
		lru := this.tail.prev
		this.removeNode(lru)
		delete(this.cache, lru.key)
	}

	// key not found in cache, add a new node and add it to front
	newNode := &Node{
		key: key,
		val: value,
	}
	this.addToFront(newNode)

	// Add new entry in the cache
	this.cache[key] = newNode

}

func main() {
	lRUCache := Constructor(2)

	lRUCache.Put(1, 1)           // cache: {1=1}
	lRUCache.Put(2, 2)           // cache: {2=2, 1=1}
	fmt.Println(lRUCache.Get(1)) // returns 1 -> cache: {1=1, 2=2}

	lRUCache.Put(3, 3)           // evicts key 2 -> cache: {3=3, 1=1}
	fmt.Println(lRUCache.Get(2)) // returns -1 (not found)

	lRUCache.Put(4, 4)           // evicts key 1 -> cache: {4=4, 3=3}
	fmt.Println(lRUCache.Get(1)) // returns -1 (not found)
	fmt.Println(lRUCache.Get(3)) // returns 3 -> cache: {3=3, 4=4}
	fmt.Println(lRUCache.Get(4)) // returns 4 -> cache: {4=4, 3=3}
}

