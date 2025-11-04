package test

import (
	"fmt"
	"testing"
)

type people struct {
	name string
}

func (p people) printName() {
	fmt.Println(p.name)
}

func changeName(p people) {
	p.name = "xuxu"
}

func TestPeoplePrintName(t *testing.T) {
	p := people{"daniel"}
	p.printName()
	(&p).printName()

}

func TestPeopleName(t *testing.T) {
	p := people{"daniel"}

	changeName(p)
	fmt.Println(p)

}

func TestStructCopy(t *testing.T) {
	p := people{"daniel"}
	var a = p
	fmt.Println(p)
	fmt.Println(a)
	a.name = "aaa"
	fmt.Println(p)
	fmt.Println(a)
}

type Test11 struct {
	age int
}

func (t *Test11) AddAge11() {
	t.age++
}

func TestBase11(t *testing.T) {
	a := Test11{1}
	a.AddAge11()
	fmt.Println(a.age) //2
}
