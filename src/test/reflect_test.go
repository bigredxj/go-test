package test

import (
	"fmt"
	"reflect"
	"testing"
)

type mystring string

type myReflect struct {
}

func TestReflect(t *testing.T) {
	s := "sss"
	r := reflect.TypeOf(s)
	fmt.Println(r)
	fmt.Println(r.Name())
	fmt.Println(r.Kind())
	//fmt.Println(r.Elem())

	var mys mystring = "rrr"
	mysR := reflect.TypeOf(mys)
	fmt.Println(mysR)
	fmt.Println(mysR.Name())
	fmt.Println(mysR.Kind())

	var myRef = myReflect{}
	myRefType := reflect.TypeOf(myRef)
	fmt.Println(myRefType)
	fmt.Println(myRefType.Name())
	fmt.Println(myRefType.Kind())
}
