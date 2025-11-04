package test

import (
	"fmt"
	"testing"
)

func TestArrayCopy(t *testing.T) {
	var a = [3]int{1, 2, 3}
	b := a
	fmt.Println(a)
	fmt.Println(b)
	b[0] = 10
	fmt.Println(a)
	fmt.Println(b)
}

func TestArrayEqual(t *testing.T) {
	var a = [3]int{1, 2, 3}
	b := [3]int{1, 2, 3}
	fmt.Println(a == b)
}
