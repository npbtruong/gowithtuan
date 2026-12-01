package context

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Ctx() {
	// hủy goroutine
	// đăt timeout
	// truyền metadata

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	ctx = context.WithValue(ctx, "priority", "high")

	var wg sync.WaitGroup

	wg.Go(func() {
		employee(ctx)
	})

	wg.Wait()
}

func employee(ctx context.Context){
	for{
		select{
		case <-ctx.Done():
			fmt.Println("Công việc bị hủy:",ctx.Err())
			return
		default:
			priority := ctx.Value("priority")
			fmt.Println("Công việc đang thực hiện với độ ưu tiên:", priority)
			time.Sleep(500* time.Millisecond)
		}
	}
}
