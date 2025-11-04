package test

import (
	"fmt"
	"github.com/imdario/mergo"
	"testing"
)

type childMerge struct {
	childName string
}

type myMerge struct {
	name  string
	age   int
	books [2]string
	child childMerge
}

func TestMerge(t *testing.T) {
	child := childMerge{"myChild"}
	var a = &myMerge{name: "vvv"}
	var b = myMerge{name: "aaa", age: 10, child: child, books: [2]string{"wuxia", "xuanyi"}}
	mergo.Merge(a, b, mergo.WithOverride)
	fmt.Println(*a)
	fmt.Println(b)
	a.books[0] = "aiqing"
	fmt.Println(*a)
	fmt.Println(b)
}
