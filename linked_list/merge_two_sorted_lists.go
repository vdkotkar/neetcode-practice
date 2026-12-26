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
You are given the heads of two sorted linked lists list1 and list2.

Merge the two lists into one sorted list. The merged list must contain all the original nodes, with their links rearranged so that the values are in non-decreasing order.

Return the head of the merged linked list.

Example 1:
Input: list1 = [1,2,4], list2 = [1,3,4]
Output: [1,1,2,3,4,4]

Example 2:
Input: list1 = [], list2 = []
Output: []

Example 3:
Input: list1 = [], list2 = [0]
Output: [0]
*/

func mergeTwoLists(list1 *Node, list2 *Node) *Node {
	// create a dummy entry with 0 value to avoid extra code of copying data (1st node)
	// to mList head and then iterating over list1 and list2 as below.
	// Note that we need to return mList.next in the end, as first node is dummy node with 0 value.
	mList := &Node{} // var mList *Node = &Node{} ... same
	tmpPtr := mList

	for list1 != nil && list2 != nil {
		if list1.data <= list2.data {
			tmpPtr.next = list1
			list1 = list1.next
		} else {
			tmpPtr.next = list2
			list2 = list2.next
		}
		tmpPtr = tmpPtr.next
	}

	// If there are remaining elements in either list1 or list2, then append those to the
	// linked list directly (as it is already sorted array)
	if list1 != nil {
		tmpPtr.next = list1
	}
	if list2 != nil {
		tmpPtr.next = list2
	}

	return mList.next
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
	ll1.insert(4)

	ll1.printList()

	ll2 := LinkedList{}
	ll2.insert(1)
	ll2.insert(3)
	ll2.insert(4)

	ll2.printList()

	mergedList := mergeTwoLists(ll1.head, ll2.head)
	ll := LinkedList{
		head: mergedList,
	}
	ll.printList()
}

