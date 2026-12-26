package main

import "fmt"

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
}

/*
You are given the head of a singly linked-list. The list can be represented as:

L0 → L1 → … → Ln - 1 → Ln
Reorder the list to be on the following form:

L0 → Ln → L1 → Ln - 1 → L2 → Ln - 2 → …
You may not modify the values in the list's nodes. Only nodes themselves may be changed.

Example 1:
Input: head = [1,2,3,4]
Output: [1,4,2,3]

Example 2:
Input: head = [1,2,3,4,5]
Output: [1,5,2,4,3]
*/

func reorderList(head *Node) {
	if head == nil || head.next == nil {
		return
	}

	// 1. Find the middle of the list
	slow, fast := head, head
	for fast.next != nil && fast.next.next != nil {
		slow = slow.next
		fast = fast.next.next
	}

	// 2. Split the list and reverse the second half
	second := slow.next
	slow.next = nil // Sever the connection between the first and second halves

	var prev *Node
	curr := second
	for curr != nil {
		nextTemp := curr.next
		curr.next = prev
		prev = curr
		curr = nextTemp
	}

	// 3. Merge the two halves alternately
	first := head
	second = prev // prev is now the head of the reversed second half
	for second != nil {
		tmp1, tmp2 := first.next, second.next
		first.next = second
		second.next = tmp1

		first = tmp1
		second = tmp2
	}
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

func (ll *LinkedList) printList() {
	cn := ll.head
	for cn != nil {
		fmt.Printf("%d\t", cn.data)
		cn = cn.next
	}
	fmt.Println("")
}

func main() {
	ll1 := LinkedList{}
	ll1.insert(1)
	ll1.insert(2)
	ll1.insert(3)
	ll1.insert(4)
	ll1.insert(5)

	ll1.printList()

	reorderList(ll1.head)
	ll1.printList()
}

