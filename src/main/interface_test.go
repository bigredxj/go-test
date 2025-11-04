package main

import (
	"fmt"
	"reflect"
	"testing"
)

type animal interface {
	Play()
}

type Dog struct {
}

func (d Dog) Play() {
	fmt.Println("a dog play")
}

func (d Dog) eat() {
	fmt.Println("a dog eat")
}

func Test_interface(t *testing.T) {
	var a animal = Dog{}
	var d, ok = a.(Dog)
	if ok {
		d.Play()
	}
	at := reflect.TypeOf(new(animal))
	fmt.Println(at)
	fmt.Println(at.Elem())
	dt := reflect.TypeOf(Dog{})
	fmt.Println(dt.Implements(at.Elem()))
}
