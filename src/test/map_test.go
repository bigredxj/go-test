package test

import (
	"fmt"
	"reflect"
	"testing"
)

func TestCompareMap(t *testing.T) {
	var a map[int]int
	var b map[int]int
	//fmt.Println(a == b)
	fmt.Println(reflect.DeepEqual(a, b))
}
