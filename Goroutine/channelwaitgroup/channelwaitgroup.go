package channelwaitgroup

import (
	"fmt"
	"sync"
	"time"
)

/*
TIP:
1. close(ch) channel khi ko còn dữ liệu để gửi,ko đóng khi goroutine đang gửi (Panic)
2. muốn truyền vào channel (ch <-) 1 dùng buffer 2 gửi channel vào go rountine
3. chỉ được tạo channel theo kiểu : make(chan Type)
*/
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

func Select() {
	// select tránh việc chờ tuần tự cái nào xong thì in là luôn

	ch1 := make(chan string)
	ch2 := make(chan string)
	go func() {
		time.Sleep(5 * time.Second)
		ch1 <- "Data CH1"
	}()
	go func() {
		time.Sleep(1 * time.Second)
		ch2 <- "Data CH2"
	}()

	//phải biết số lượng channel
	for i := 1; i <= 2; i++ {
		select {
		case data := <-ch1:
			fmt.Println(data)
		case data := <-ch2:
			fmt.Println(data)
		}
	}

}
