package test

import (
	"fmt"
	"testing"
)

func TestSliceDeliver(t *testing.T) {
	var a []int
	a = append(a, 1)
	fmt.Println(a)
	deliverDeliver(&a)
	fmt.Println(a)
}

// append会创建新的slice，所以必须传指针
func deliverDeliver(a *[]int) {
	for i := 0; i < 10; i++ {
		*a = append(*a, i)
	}
}
