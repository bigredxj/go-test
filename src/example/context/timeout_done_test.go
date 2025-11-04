package context

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestTimeoutDone(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // 确保在函数结束时调用cancel以释放资源

	var done = make(chan int)
	go doSomething(done)
	// 使用ctx进行你的操作，例如发起一个HTTP请求或者等待一个长时间的计算任务
	select {
	//case <- time.After(10 * time.Second) :// 模拟一个耗时操作，这里用10秒模拟答题过程
	//	fmt.Println("答题完成")
	case <-done:
		fmt.Println("答题完成")
	case <-ctx.Done(): // 如果超过5秒没有完成，将触发这里的case
		fmt.Println("答题超时，操作被取消")
	}
}

func doSomething(c chan int) {
	time.Sleep(3 * time.Second)
	fmt.Println("done>>>>>")
	c <- 1
}

func TestTimeoutDoneFor(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go worker(ctx)

	time.Sleep(10 * time.Second)
}

func worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("任务被取消，退出 Goroutine")
			return
		default:
			fmt.Println("正在执行任务...")
			time.Sleep(1 * time.Second)
		}
	}
}
