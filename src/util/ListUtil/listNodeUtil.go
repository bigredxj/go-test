package ListUtil

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func PrintListNode(list *ListNode) {
	for list != nil {
		fmt.Print(list.Val)
		fmt.Print(",")
		list = list.Next
	}
	fmt.Println()
}
func printListNode(list *ListNode) {
	for list != nil {
		fmt.Print(list.Val)
		fmt.Print(",")
		list = list.Next
	}
	fmt.Println()
}
func MockListNode(start int, num int) *ListNode {
	var result = &ListNode{
		Val:  start,
		Next: nil,
	}
	next := result
	for i := 1; i < num; i++ {
		tmp := &ListNode{
			Val:  start + i,
			Next: nil,
		}
		next.Next = tmp
		next = tmp
	}
	return result
}

func MergeTwoLists(a *ListNode, b *ListNode) *ListNode {
	var result = &ListNode{}
	next := result
	for a != nil && b != nil {
		if a.Val < b.Val {
			next.Next = a
			a = a.Next
		} else {
			next.Next = b
			b = b.Next
		}
		next = next.Next
	}

	if a != nil {
		next.Next = a
	}
	if b != nil {
		next.Next = b
	}
	return result.Next
}
