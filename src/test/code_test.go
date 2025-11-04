package test

import (
	"fmt"
	"testing"
)

func TestArray2(t *testing.T) {
	var num = 3
	var arr = make([][]int, num)
	for i := 0; i < num; i++ {
		arr[i] = make([]int, num)
	}

	var flag = 4
	var s1 = 0
	var s2 = 0
	switch flag {
	case 1:
		s1 = 0
		s2 = 0
	case 2:
		s1 = 0
		s2 = num - 1
	case 3:
		s1 = num - 1
		s2 = num - 1
	case 4:
		s1 = num - 1
		s2 = 0
	default:
		s1 = 0
		s2 = 0
	}

	for i := 1; i <= num*num; i++ {
		switch flag {
		case 1:
			if arr[s1][s2] == 0 {
				arr[s1][s2] = i
				s2++
			}
			if s2 == num || arr[s1][s2] > 0 {
				s2--
				s1++
				flag = 2
			}
		case 2:
			if arr[s1][s2] == 0 {
				arr[s1][s2] = i
				s1++
			}
			if s1 == num || arr[s1][s2] > 0 {
				s1--
				s2--
				flag = 3
			}
		case 3:
			if arr[s1][s2] == 0 {
				arr[s1][s2] = i
				s2--
			}
			if s2 == -1 || arr[s1][s2] > 0 {
				s2++
				s1--
				flag = 4
			}
		case 4:
			if arr[s1][s2] == 0 {
				arr[s1][s2] = i
				s1--
			}
			if s1 == -1 || arr[s1][s2] > 0 {
				s2++
				s1++
				flag = 1
			}
		default:
			fmt.Println("err")
		}

	}

	for i := 0; i < num; i++ {
		for j := 0; j < num; j++ {
			fmt.Printf("%2d", arr[i][j])
			fmt.Print(",")
		}
		fmt.Println()
	}
}
