package main

import (
	"fmt"
	"test/src/entity"
)

func main4() {
	a := []int64{1, 2, 3}
	for index, v := range a {
		fmt.Print(index)
		fmt.Print(",")
		fmt.Println(v)
	}

	sList := make([]entity.Student, 3, 10)
	s1 := entity.Student{Name: "徐静", Age: 10, Sex: true}
	s1.SubAge()
	sList = append(sList, s1)
	fmt.Println(len(sList))
	fmt.Println(sList)

}
