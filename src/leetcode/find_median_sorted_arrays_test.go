package leetcode

import (
	"fmt"
	"testing"
)

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	var result float64

	len1 := len(nums1)
	len2 := len(nums2)
	var index = (len1 + len2) / 2
	if (len1+len2)%2 == 0 {
		result = float64(findMedianByIndex(nums1, nums2, index)+findMedianByIndex(nums1, nums2, index+1)) / 2
	} else {
		result = float64(findMedianByIndex(nums1, nums2, index+1))
	}

	return result
}

func min(a int, b int) int {
	if a > b {
		return b
	} else {
		return a
	}
}

func findMedianByIndex(nums1 []int, nums2 []int, step int) int {
	var result int
	len1 := len(nums1)
	len2 := len(nums2)
	index1 := 0
	index2 := 0
	for {
		if index1 == len1 {
			return nums2[index2+step-1]
		}

		if index2 == len2 {
			return nums1[index1+step-1]
		}

		if step == 1 {
			return min(nums1[index1], nums2[index2])
		}

		middle := step / 2
		newIndex1 := min(index1+middle-1, len1-1)
		newIndex2 := min(index2+middle-1, len2-1)

		num1 := nums1[newIndex1]
		num2 := nums2[newIndex2]

		if num1 < num2 {
			step = step - (newIndex1 - index1) - 1
			index1 = newIndex1 + 1
		} else {
			step = step - (newIndex2 - index2) - 1
			index2 = newIndex2 + 1
		}

	}

	return result
}

func TestAddTwoNumbers(t *testing.T) {
	s1 := []int{1, 2}
	s2 := []int{3, 4}
	fmt.Println(findMedianSortedArrays(s1, s2))
}
