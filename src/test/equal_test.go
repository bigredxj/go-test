package test

import (
	"fmt"
	"reflect"
	"testing"
)

type Animal struct {
	Color string
}

type Dog struct {
	Name string
	Age  int
	Animal
	Arr []int
}

type Cat struct {
	Name string
	Age  int
	Animal
	b []int
}

func TestReflectDeepEqual(t *testing.T) {
	arr := []int{1}
	arr2 := []int{1}
	ani := Animal{"red"}
	dog := Dog{Name: "dog", Age: 1, Animal: ani, Arr: arr}
	cat := Dog{Name: "dog", Age: 1, Animal: ani, Arr: arr2}

	//fmt.Println(dog == cat)
	fmt.Println(reflect.DeepEqual(dog, cat))

	a := map[string]int{"one": 1, "two": 2}
	b := map[string]int{"one": 1, "two": 2}

	fmt.Println(reflect.DeepEqual(a, b)) // 输出: true

	c := []int{1, 2, 3}
	d := []int{1, 2, 3}

	fmt.Println(reflect.DeepEqual(c, d)) // 输出: false

}
