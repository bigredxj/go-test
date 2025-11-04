package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

var locker sync.Mutex
var condA = sync.NewCond(&locker)
var condB = sync.NewCond(&locker)
var condC = sync.NewCond(&locker)
var tag = 1

func printA() {
	locker.Lock()
	defer locker.Unlock()
	for i := 0; i < 10; i++ {
		if tag != 1 {
			condA.Wait()
		}
		fmt.Print("A")
		tag = 2
		condB.Signal()
	}
}

func printB() {
	locker.Lock()
	defer locker.Unlock()
	for i := 0; i < 10; i++ {
		if tag != 2 {
			condB.Wait()
		}
		fmt.Print("B")
		tag = 3
		condC.Signal()
	}
}

func printC() {
	locker.Lock()
	defer locker.Unlock()
	for i := 0; i < 10; i++ {
		if tag != 3 {
			condC.Wait()
		}
		fmt.Println("C")
		tag = 1
		condA.Signal()
	}
}
func TestPrintAbc(t *testing.T) {
	go printA()
	go printB()
	go printC()
	time.Sleep(100000)
}
