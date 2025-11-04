package test

import (
	"fmt"
	"testing"
)

type animal interface {
	callName()
}

type snake struct {
}

type cobra struct {
	snake
}

func (s snake) callName() {
	fmt.Println("a snake")
}
func TestType(t *testing.T) {
	var a interface{} = cobra{}
	x, ok := a.(cobra)
	fmt.Println(ok)
	x.callName()
}
