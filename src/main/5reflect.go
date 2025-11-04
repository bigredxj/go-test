package main

import (
	"fmt"
	"reflect"
	"test/src/entity"
	"test/src/util/structUtil"
)

func main5() {
	dog := entity.Student{}
	structUtil.SetValue(&dog, "Name", "xujing")
	structUtil.PrintValues(dog)

	var t reflect.Type = reflect.TypeOf(dog)
	fmt.Println(t)
	fmt.Println(t.Name())
	fmt.Println(t.Kind())

	var v reflect.Value = reflect.ValueOf(dog)
	fmt.Println(v)
	fmt.Println(v.Kind())

	var c1 chan uint
	t1 := reflect.TypeOf(c1)
	fmt.Println(t1.Name())
	fmt.Println(t1.ChanDir() == reflect.BothDir)
	fmt.Println(t1.Kind())
	fmt.Println(t1.Elem())

	var a string = "daniel"
	av := reflect.ValueOf(&a).Elem()

	av.Set(reflect.ValueOf("ccc"))

	fmt.Println(a)
	fmt.Println(av)

}
