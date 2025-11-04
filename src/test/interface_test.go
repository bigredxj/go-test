package test

import (
	"fmt"
	"testing"
)

type tree interface {
	getName() string
	getColor() string
}

type tao struct {
}

func (t tao) getName() string {
	return "tao"
}
func (t tao) getColor() string {
	return "red"
}

type li struct {
}

func (l li) getName() string {
	return "li"
}
func (l li) getColor() string {
	return "white"
}

type TreeClient[T tree] struct {
	getName      func(T tree) string
	getColor     func(T tree) string
	getNameColor func(T tree) string
}

func getColor(t tree) string {
	return t.getColor()
}
func getName(t tree) string {
	return t.getName()
}
func getNameColor(t tree) string {
	return t.getName() + "." + t.getColor()
}

func TestInterface(t *testing.T) {

	var f = func(t tree) string {
		return "tree." + t.getColor()
	}
	client := TreeClient[li]{getName, getColor, f}
	litree := li{}

	namecolor := client.getNameColor(litree)
	fmt.Println(namecolor)

}

func getColorPointer(t tree) string {
	fmt.Printf("%p", &t)
	fmt.Println()
	return t.getColor()
}
func TestInterfacePointer(t *testing.T) {
	litree := li{}
	fmt.Printf("%p", &litree)
	fmt.Println()

	fmt.Println(getColorPointer(litree))
}

func TestInterface1(t *testing.T) {
	var a interface{} = 40
	var b, ok = a.(int)
	fmt.Println(b)
	fmt.Println(ok)
}
