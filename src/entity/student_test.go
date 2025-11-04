package entity

import (
	"fmt"
	"testing"
)

func TestStudent(t *testing.T) {
	var s = &Student{
		Name: "xuxu",
		Age:  33,
		Sex:  false,
	}

	s.AddAge()
	fmt.Println(s)
}
