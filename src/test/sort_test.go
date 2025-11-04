package test

import (
	"fmt"
	"sort"
	"testing"
)

func TestSort(t *testing.T) {
	var nums = []int{6, 7, 3, 4}
	sort.Slice(nums, func(i, j int) bool {
		return !(nums[i] < nums[j])
	})
	fmt.Println(nums)
}

func fastSort(nums []int, start int, end int) {
	s := start
	e := end
	if start < end {
		for start < end {
			for nums[end] >= nums[s] && start < end {
				end--
			}

			if nums[start] <= nums[s] && start < end {
				start++
			}
			if start < end {
				tmp := nums[start]
				nums[start] = nums[end]
				nums[end] = tmp
			}
		}
		tmp := nums[start]
		nums[start] = nums[s]
		nums[s] = tmp

		fastSort(nums, s, start-1)

		fastSort(nums, start+1, e)
	}

}
