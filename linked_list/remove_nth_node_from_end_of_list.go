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
Given the head of a linked list, remove the nth node from the end of the list and return its head.

Example 1:
Input: head = [1,2,3,4,5], n = 2
Output: [1,2,3,5]

Example 2:
Input: head = [1], n = 1
Output: []

Example 3:
Input: head = [1,2], n = 1
Output: [1]
*/

func removeNthFromEnd(head *Node, n int) *Node {
	if head == nil {
		return nil
	}

	newList := &Node{}
	newList.next = head
	ptr1, ptr2 := newList, newList
	for i := 0; i < n; i++ {
		ptr2 = ptr2.next
	}

	for ptr2.next != nil {
		ptr1 = ptr1.next
		ptr2 = ptr2.next
	}

	if ptr1.next != nil {
		ptr1.next = ptr1.next.next
	}

	return newList.next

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

	llhead := removeNthFromEnd(ll1.head, 2)
	ll := LinkedList{
		head: llhead,
	}
	ll.printList()
}

