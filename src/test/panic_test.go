package test

import (
	"fmt"
	"testing"
)

func TestDefer(t *testing.T) {
	defer func() {
		fmt.Println("first defer")
		r := recover()
		fmt.Println(r)
	}()

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("seconrecover:", r)
		}
	}()

	defer fmt.Println("third defer")
	fmt.Println(1)
	a := 1 - 1
	c := 1 / a
	fmt.Println(c)
	defer fmt.Println("defer 2")
	fmt.Println(2)
}

func TestDeferReturn(t *testing.T) {
	a := testDeferReturn0()
	fmt.Println(a)
	fmt.Println(a == "")
}

func testDeferReturn0() (result string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("seconrecover:", r)
			result = "bbb"
		}
	}()
	a := 1 - 1
	c := 1 / a
	fmt.Println(c)
	fmt.Println("aaaaaaaa")
	result = "aaa"
	return
}
