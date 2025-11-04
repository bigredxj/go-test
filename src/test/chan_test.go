package test

import (
	"fmt"
	"testing"
	"time"
)

func TestChan(t *testing.T) {
	c := make(chan int)
	go func() {
		fmt.Println("aaa")
		c <- 1
		fmt.Println("ccc")
		c <- 1
		fmt.Println("ddd")

	}()
	<-c
	fmt.Println("bbb")
	time.Sleep(10 * time.Second)
}

func TestChan1(t *testing.T) {
	var c = make(chan int, 10)
	go func() {
		fmt.Println("time sleep 5 second...")
		time.Sleep(5 * time.Second)
		c <- 2
		close(c)
	}()

	c <- 1
	for v := range c {
		fmt.Println(v)
	}
	fmt.Println("finish")
}
func TestCompareChan(t *testing.T) {
	a := make(<-chan int, 2)
	b := make(chan int, 2)

	fmt.Println(a == b)

	var aaa chan int
	var bbb chan int
	fmt.Println(aaa)
	fmt.Println(aaa == bbb)
}
func printChan(c chan int) {
	a := <-c
	fmt.Println(a)
	time.Sleep(3 * time.Second)
	fmt.Println(<-c)
	fmt.Println(<-c)
	fmt.Println(<-c)
	fmt.Println("end")

}
