/*
Given head, the head of a linked list, determine if the linked list has a cycle in it.

There is a cycle in a linked list if there is some node in the list that can be reached again by continuously following the next pointer. Internally, pos is used to denote the index of the node that tail's next pointer is connected to. Note that pos is not passed as a parameter.

Return true if there is a cycle in the linked list. Otherwise, return false.

Example 1:
Input: head = [3,2,0,-4], pos = 1
Output: true
Explanation: There is a cycle in the linked list, where the tail connects to the 1st node (0-indexed).

Example 2:
Input: head = [1,2], pos = 0
Output: true
Explanation: There is a cycle in the linked list, where the tail connects to the 0th node.

Example 3:
Input: head = [1], pos = -1
Output: false
Explanation: There is no cycle in the linked list.
*/
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

// easy solution - store the visited node's pointer in a hash map and if we
// visit the same node again, then there is a cycle
func hasCycle(head *ListNode) bool {
    visited := make(map[*ListNode]bool)

    curr := head
    for curr != nil {
        visited[curr] = true

        if visited[curr.Next] {
            return true
        }
	curr = curr.Next
    }

    return false
}

// The optimal way to detect a cycle in a linked list is Floyd’s Tortoise and Hare (two-pointer) algorithm,
// which runs in O(n) time and O(1) space.
func hasCycle(head *ListNode) bool {
    slow, fast := head, head

    for fast != nil && fast.Next != nil {
        slow = slow.Next
        fast = fast.Next.Next

        if slow == fast {
            return true
        }
    }

    return false
}

