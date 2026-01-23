package gotutorial

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

/*
	Context is for make sure go routine is destrooy
*/

func CreateCounter(ctx context.Context) chan int {

	destination := make(chan int)

	go func() {
		counter := 1
		for {
			select {
			// if context done, delete go routine
			case <-ctx.Done():
				return
			default:
				// push to channel
				destination <- counter
				counter++
			}
		}
	}()

	return destination
}

func TestContextWithCancel(t *testing.T) {
	fmt.Printf("Total Goroutine %v\n", runtime.NumGoroutine())

	ctx, cancel := context.WithCancel(context.Background())
	// alternative can using withDeadline / withTimeout
	// ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)

	destination := CreateCounter(ctx)

	// also it can using defer, actually goroutine is cancel, but its not show in println
	// defer cancel()

	// consume channel
	for v := range destination {
		fmt.Printf("Counter ke %v\n", v)

		if v == 10 {
			break
		}
	}

	cancel()

	time.Sleep(2 * time.Second)

	fmt.Printf("Total Goroutine %v\n", runtime.NumGoroutine())

}
