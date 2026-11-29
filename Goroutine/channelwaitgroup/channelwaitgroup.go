package channelwaitgroup

import (
	"fmt"
	"sync"
	"time"
)

func task(i int, ch chan<- string) {
	fmt.Printf("Bắt đầu task %d \n", i)
	time.Sleep(1 * time.Second)
	ch <- fmt.Sprintf("Kết thúc task %d \n", i)
	ch <- fmt.Sprintf("Kết thúc task %d \n", i)
}

func Channelwaitgroup() {
	start := time.Now()

	var wg sync.WaitGroup
	channel := make(chan string)

	for i := 1; i <= 4; i++ {
		wg.Go(func() {
			task(i, channel)
		})
	}

	// bỏ goroutine này thì phải thêm buffer
	go func() {
		wg.Wait()      // đợi xong hết goroutine
		close(channel) // đóng channel tránh panic range channel
	}()

	for value := range channel {
		fmt.Print(value)
	}

	fmt.Println("Tổng thời gian hoàn thành ", time.Since(start))
}
