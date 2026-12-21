package main

import "fmt"

/*
Given the head of a singly linked list, reverse the list, and return the reversed list.

Example 1:
Input: head = [1,2,3,4,5]
Output: [5,4,3,2,1]

Example 2:
Input: head = [1,2]
Output: [2,1]

Example 3:
Input: head = []
Output: []
*/

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
}

func (ll *LinkedList) insert(data int) {
	nn := &Node{
		data: data,
		next: nil,
	}

	cn := ll.head
	if cn == nil {
		ll.head = nn
	} else {
		for cn.next != nil {
			cn = cn.next
		}
		cn.next = nn
		//nn.next = nil
	}
}

func (ll *LinkedList) reverse() {
	curNode := ll.head
	if curNode == nil {
		return
	}

	var prevNode *Node
	for curNode != nil {
		nextNode := curNode.next
		curNode.next = prevNode
		prevNode = curNode
		curNode = nextNode
	}
	ll.head = prevNode
}

func reverseRecur(curr *Node) *Node {
	// Base case: empty list or reached the last node (the new head)
	if curr == nil || curr.next == nil {
		return curr
	}

	// Reverse the rest of the list and bubble up the new head
	newHead := reverseRecur(curr.next)

	// Point the next node back to the current node, then sever the old forward link
	curr.next.next = curr
	curr.next = nil

	return newHead
}

func (ll *LinkedList) reverseRecursive() {
	ll.head = reverseRecur(ll.head)
}

func (ll *LinkedList) printList() {
	cn := ll.head
	for cn != nil {
		fmt.Printf("%d\t", cn.data)
		cn = cn.next
	}
	fmt.Println("")
}

func main() {
	ll := LinkedList{}
	ll.insert(1)
	ll.insert(2)
	ll.insert(3)
	ll.insert(4)
	ll.insert(5)
	ll.printList()

	ll.reverse()
	ll.printList()

	ll.reverseRecursive()
	ll.printList()
}

