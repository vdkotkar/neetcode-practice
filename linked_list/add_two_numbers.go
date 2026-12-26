package main

import "fmt"

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
}

func addTwoNumbers(l1 *Node, l2 *Node) *Node {
	if l1 == nil && l2 == nil {
		return nil
	}

	newList := &Node{}
	curr := newList

	carry := 0
	// We can optimise following conditions like for l1 != nil || l2 != nil || carry != 0
	// to remove redundant code
	// in that case we need to handle if l1! = nil and l2 != nil conditions carefully in the for loop
	for l1 != nil && l2 != nil {
		a := l1.data
		b := l2.data

		res := a + b + carry
		if res > 9 {
			res = res - 10
			carry = 1
		} else {
			carry = 0
		}

		node := &Node{
			data: res,
		}
		curr.next = node
		curr = curr.next
		l1 = l1.next
		l2 = l2.next
	}

	for l1 != nil {
		res := l1.data + carry
		if res > 9 {
			res = res - 10
			carry = 1
		} else {
			carry = 0
		}
		node := &Node{
			data: res,
		}
		curr.next = node
		curr = curr.next
		l1 = l1.next
	}
	for l2 != nil {
		res := l2.data + carry
		if res > 9 {
			res = res - 10
			carry = 1
		} else {
			carry = 0
		}
		node := &Node{
			data: res,
		}
		curr.next = node
		curr = curr.next
		l2 = l2.next
	}
	if carry != 0 {
		node := &Node{
			data: carry,
		}
		curr.next = node
		curr = curr.next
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
	ll1.insert(9)
	ll1.insert(9)
	ll1.insert(9)
	//ll1.insert(3)

	ll1.printList()

	ll2 := LinkedList{}
	ll2.insert(9)
	//ll2.insert(6)
	//ll2.insert(4)

	ll2.printList()

	llhead := addTwoNumbers(ll1.head, ll2.head)
	ll := LinkedList{
		head: llhead,
	}
	ll.printList()
}

