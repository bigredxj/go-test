package main

import (
	"fmt"
	"reflect"
)

type person struct {
	name string
}

func main() {
	m1 := make(map[int]int)
	m2 := make(map[int]int)
	fmt.Println(reflect.DeepEqual(m1, m2)) // true

	var slice1 []int = []int{1, 2, 3}
	var slice2 []int = []int{1, 2, 3}
	fmt.Println(reflect.DeepEqual(slice1, slice2)) // true

	f := func(int) int { return 1 }
	g := func(int) int { return 1 }
	fmt.Println(reflect.DeepEqual(f, g))                // false
	fmt.Println(reflect.TypeOf(f) == reflect.TypeOf(g)) // true
}
