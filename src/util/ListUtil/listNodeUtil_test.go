package ListUtil

import (
	"testing"
)

func TestTwoListMerge(t *testing.T) {

	a := MockListNode(1, 3)
	b := MockListNode(4, 3)
	PrintListNode(a)
	PrintListNode(b)

	r := mergeTwoLists(nil, b)
	PrintListNode(r)

}

func TestMergeLists(t *testing.T) {
	a := MockListNode(1, 4)
	PrintListNode(a)
	r := reverseKGroup(a, 2)
	PrintListNode(r)
}

func mergeTwoLists(a *ListNode, b *ListNode) *ListNode {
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

func mergeKLists(lists []*ListNode) *ListNode {
	return merge(lists, 0, len(lists)-1)
}

func merge(lists []*ListNode, start int, end int) *ListNode {
	var result *ListNode

	if end-start == 1 {
		result = mergeTwoLists(lists[start], lists[end])
	} else if end == start {
		result = lists[start]
	} else {
		mid := (end + start) / 2
		r1 := merge(lists, start, mid)
		r2 := merge(lists, mid+1, end)
		result = mergeTwoLists(r1, r2)
	}
	return result
}

func reverseKGroup(head *ListNode, k int) *ListNode {
	var first *ListNode
	var end = &ListNode{}
	var last *ListNode
	var pre *ListNode

	var tag = false
	for head != nil {
		pre = nil
		last = head
		i := 0
		for i < k {
			tmp := head
			if head != nil {
				head = head.Next
				tmp.Next = pre
				pre = tmp
				i++
			} else {
				var tail *ListNode
				for pre != last {
					tmp1 := pre
					pre = pre.Next
					tmp1.Next = tail
					tail = tmp1
				}
				pre.Next = tail
				break
			}
		}
		if tag == false {
			first = pre
			tag = true
		}
		if i == k {
			end.Next = pre
			end = last
			end.Next = head
		}
	}

	return first
}
