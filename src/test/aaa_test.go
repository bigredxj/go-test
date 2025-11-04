package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestAAA(t *testing.T) {
	locker := sync.Mutex{}
	condA := sync.NewCond(&locker)
	condB := sync.NewCond(&locker)
	condC := sync.NewCond(&locker)
	tag := 1

	go func() {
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
	}()

	go func() {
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
	}()

	go func() {
		locker.Lock()
		defer locker.Unlock()
		for i := 0; i < 10; i++ {
			if tag != 1 {
				condC.Wait()
			}
			fmt.Println("C")
			tag = 3
			condA.Signal()

		}
	}()

	time.Sleep(time.Second * 10)
}
