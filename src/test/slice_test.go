package test

import (
	"fmt"
	"reflect"
	"testing"
)

func TestSliceLength(t *testing.T) {
	a := []int{1, 2, 3, 4, 5, 6}
	b := a[0:3]
	fmt.Println(b)

	fmt.Println(len(b))
	aa := []int{}
	fmt.Println(len(aa))

}

func TestCompareSlice(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}

	fmt.Println(reflect.DeepEqual(a, b))
}
func TestMapSlice(t *testing.T) {
	cmd := []string{"kubectl", "gp", "-n test"}
	argMap := map[string][]string{
		"gp": []string{"get", "pod"},
	}

	for i, arg := range cmd {
		v, ok := argMap[arg]
		if ok {
			v = append(v, cmd[i+1:]...)
			cmd = append(cmd[0:i], v...)

			break
		}
	}

	fmt.Println(cmd)
}

// 期望的容量如果比现有的二倍还大，那么newcap直接等于期望的容量。
// 如果期望容量在原容量2倍范围内，且原容量小于256，那么newcap就是原容量2倍。
// 如果原容量超了256，那么就循环每次增加（1.25x+192）
// 借助et进行内存对齐。
func TestExtendSlice(t *testing.T) {
	a := []int{1, 2, 3, 4, 5}
	fmt.Println(len(a))
	fmt.Println(cap(a))

	b := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	a = append(a, b...)
	fmt.Println(len(a))
	fmt.Println(cap(a))
}

// slice是浅复制
func TestSliceCopy(t *testing.T) {
	var a = []int{1, 2, 3}
	b := a
	fmt.Println(a)
	fmt.Println(b)
	b[0] = 10
	fmt.Println(a)
	fmt.Println(b)
}

func TestMake(t *testing.T) {
	var s = make([]string, 3)
	s = append(s, "a")
	for i, a := range s {
		fmt.Printf("%d-->%s", i, a)
		fmt.Println()
	}

}

func TestEqualWithItems(t *testing.T) {
	a := []string{"()(())(())", "(())(())()", "((())(()))", "()()()()()", "(()()()())", "()(()()())", "(()()())()", "((()()()))", "()()(()())", "()(()())()", "(()(()()))", "(()())()()", "((()())())", "()((()()))", "((()()))()", "(((()())))", "()()()(())", "()()(())()", "(()()(()))", "()(())()()", "(()(())())", "()(()(()))", "(()(()))()", "((()(())))", "(())()()()", "((())()())", "()((())())", "((())())()", "(((())()))", "()()((()))", "()((()))()", "(()((())))", "((()))()()", "(((()))())", "()(((())))", "(((())))()", "((((()))))"}
	b := []string{"((((()))))", "(((()())))", "(((())()))", "(((()))())", "(((())))()", "((()(())))", "((()()()))", "((()())())", "((()()))()", "((())(()))", "((())()())", "((())())()", "((()))(())", "((()))()()", "(()((())))", "(()(()()))", "(()(())())", "(()(()))()", "(()()(()))", "(()()()())", "(()()())()", "(()())(())", "(()())()()", "(())((()))", "(())(()())", "(())(())()", "(())()(())", "(())()()()", "()(((())))", "()((()()))", "()((())())", "()((()))()", "()(()(()))", "()(()()())", "()(()())()", "()(())(())", "()(())()()", "()()((()))", "()()(()())", "()()(())()", "()()()(())", "()()()()()"}
	mapA := make(map[string]int, len(a))
	println(len(a))
	println(len(b))
	for _, i := range a {
		_, ok := mapA[i]
		if ok {
			println(i)

		}
		mapA[i] = 0

	}
	for _, i := range b {
		_, ok := mapA[i]
		if ok == false {
			println(i)
		}

	}
}
