package test

import (
	"testing"
	"time"
)

var chA = make(chan int)
var chB = make(chan int)
var chC = make(chan int)

func printAA() {
	for i := 0; i < 10; i++ {
		<-chA
		print("A")
		chB <- 1
	}
	<-chA
}

func printBB() {
	for i := 0; i < 10; i++ {
		<-chB
		print("B")
		chC <- 1
	}
}

func printCC() {
	for i := 0; i < 10; i++ {
		<-chC
		println("C")
		chA <- 1
	}
}

func TestAbc(t *testing.T) {

	go printAA()
	go printBB()
	go printCC()
	chA <- 1
	time.Sleep(10 * time.Second)

}
