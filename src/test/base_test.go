package test

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"
)

func TestBase1(t *testing.T) {
	ba := ".*"
	for i := 0; i < len(ba); i++ {
		fmt.Println(ba[i])
	}

	fmt.Println(-1 & 1)
}
func TestArray(t *testing.T) {
	var d = [5]int{1, 2, 3, 4, 5}

	//var c = d[2:4]

	fmt.Println(reflect.TypeOf(d))
	fmt.Println(reflect.TypeOf(d).Elem())
	fmt.Println(d)

}

func TestSlice11(t *testing.T) {

	var d = []int{1, 2, 3, 4, 5}

	var c = d[2:4]
	c = append(d, 6)
	fmt.Println(reflect.TypeOf(c))
	fmt.Println(reflect.TypeOf(c).Elem())
	fmt.Println(c)

}

type Test struct {
	age  int
	Name string
}

func (t Test) AddAge() {
	t.age++
}

type pet interface {
	park()
}
type dog struct{}

func (d dog) park() {
	fmt.Println("a dog")
}
func TestBase(t *testing.T) {
	var a = []int{1, 20, 3}
	sort.Ints(a)
	fmt.Println(a)
}

func TestSlice(t *testing.T) {
	var a = []int{1, 20, 3}

	fmt.Println(a)
}

func TestTimeInterval(t *testing.T) {
	start := time.Now()
	// 执行一些操作
	time.Sleep(5 * time.Second) // 模拟耗时操作

	end := time.Now()
	duration := end.Sub(start) // 获取时间差
	fmt.Println(duration)
	fmt.Printf("执行时间: %s\n", duration)
}
