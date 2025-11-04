package test

import (
	"fmt"
	"testing"
	"time"
)

var water int64 = 0
var rate int64 = 3
var lastTime = time.Now().UnixMilli()

func acquire() bool {
	var b = false
	var now = time.Now().UnixMilli()
	var leakWater = (now - lastTime) * rate / 1000
	water = water - leakWater
	if water < 0 {
		water = 0
	}

	if water < rate {
		lastTime = now
		water++
		b = true

	} else {
		b = false
	}
	return b
}

func TestLeakBucket(t *testing.T) {
	for i := 0; i < 10; i++ {
		go func() {
			b := acquire()
			fmt.Print(i)
			fmt.Print(">>>")
			fmt.Println(b)

		}()
	}

	time.Sleep(3 * time.Second)
}
