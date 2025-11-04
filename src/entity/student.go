package entity

import "fmt"

type Student struct {
	Name string
	Age  uint8
	Sex  bool
}

func (stu *Student) Play() {
	fmt.Println("a student play")
}

func (stu *Student) AddAge() {
	stu.Age++
}

func (stu Student) SubAge() {
	stu.Age--
}
