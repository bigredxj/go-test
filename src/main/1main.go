package main

import (
	"fmt"
	_ "test/src/calculator"
	"test/src/entity"
	"time"
)

func main1() {
	fmt.Println(time.Now())
	var student = entity.Student{Name: "徐晶", Age: 11, Sex: true}
	var stuu = &entity.Student{Name: "徐晶", Age: 11, Sex: true}

	stuu.AddAge()
	fmt.Println(student)
	fmt.Println(stuu)

	var px *int32 = new(int32)
	fmt.Printf("%p\n", px)
	fmt.Printf("%v\n", px)

	var stu = new(entity.Student)

	stu.AddAge()
	fmt.Println(*stu)

	var add = func(a, b int) int {
		return a + b
	}
	var d = add(10, 2)
	fmt.Println(d)

	go func() {
		fmt.Println("go go go")
	}()
	time.Sleep(10)

	func(who string) {
		fmt.Printf("hello ,%s\n", who)
	}("daniel")

	var a40 interface{} = 40
	var a41, ok = a40.(int)
	fmt.Println(ok)
	fmt.Println(a41)
	switch a40.(type) {
	case int64:
		fmt.Println("is int64")
	case int:
		fmt.Println("is int")
	}

	var ch50 rune = 'a'
	var ch51 int32 = 'a'
	fmt.Println(ch50 == ch51)

}
