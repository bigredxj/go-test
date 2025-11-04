package test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func findUser(ctx context.Context, id int) {
	//输出ctx结束时间
	fmt.Println(ctx.Deadline())
	for {
		//模拟根据id查找用户
		time.Sleep(2 * time.Second)
		select {
		case <-ctx.Done():
			fmt.Println("ctx被取消，查找结束")
			fmt.Println(ctx.Err())
			fmt.Println(time.Now())
			return
		default:
			fmt.Println("正在查找中...")
		}
	}
}

func TestContext(t *testing.T) {
	fmt.Println(time.Now())
	ctx, _ := context.WithDeadline(context.Background(), time.Now().Add(10*time.Second))
	go findUser(ctx, 100)
	time.Sleep(20 * time.Second)
}

func TestContextDeadline(t *testing.T) {
	fmt.Println(time.Now())
	ctx, _ := context.WithDeadline(context.Background(), time.Now().Add(10*time.Second))
	deadline, ok := ctx.Deadline()
	fmt.Println(deadline)
	fmt.Println(deadline)
	fmt.Println(ok)
	subCtx, subCancel := context.WithCancel(ctx)
	fmt.Println(subCtx.Deadline())
	subCancel()
	<-subCtx.Done()
	fmt.Println("sub cancel()")
	<-ctx.Done()
	fmt.Println(time.Now())
	fmt.Println(ctx.Err())
}

func TestContextDone(t *testing.T) {
	//ctx := context.Background()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ctx.Done()
	fmt.Println(">>>>>>>>>>>>>>>>>>>>>>>>>")
}

func TestContextErr(t *testing.T) {
	ctx, _ := context.WithDeadlineCause(context.Background(),
		time.Now().Add(10*time.Second), errors.New("my error"))
	fmt.Println(context.Cause(ctx))
	time.Sleep(11 * time.Second)
	fmt.Println(context.Cause(ctx))
}

func TestContextValue(t *testing.T) {
	ctx := context.WithValue(context.TODO(), "name", "daniel")
	fmt.Println(ctx.Value("name"))
}

func TestContextDeadlineCause(t *testing.T) {
	ctx, _ := context.WithDeadlineCause(context.Background(),
		time.Now().Add(10*time.Second), errors.New("my error"))
	fmt.Println(context.Cause(ctx))
	time.Sleep(11 * time.Second)
	fmt.Println(context.Cause(ctx))
}

func TestContextDeadline2(t *testing.T) {
	fmt.Println(time.Now())
	ctx, _ := context.WithDeadline(context.Background(), time.Now().Add(10*time.Second))
	fmt.Println(ctx.Deadline())
	ctx2, _ := context.WithDeadline(ctx, time.Now().Add(5*time.Second))
	fmt.Println(ctx2.Deadline())
	fmt.Println(ctx.Deadline())
}
