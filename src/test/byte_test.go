package test

import (
	"fmt"
	"testing"
)

func TestByte(t *testing.T) {
	var data [2]rune
	data[0] = 'T'
	data[1] = '徐'
	fmt.Println(data)
	var str string = string(data[:])
	fmt.Println(str)
}
