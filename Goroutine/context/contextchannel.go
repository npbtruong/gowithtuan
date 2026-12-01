package context

import (
	"context"
	"fmt"
	"time"
)

func sendMail(ctx context.Context, ch chan<- string) {
	fmt.Println("Bắt đầu gửi mail")
	select {
	case <-time.After(1 * time.Second):
		ch <- "ĐÃ GỬI MAIL"
	case <-ctx.Done():
		fmt.Println("HỦI GỬI MAIL")
		return
	}

}

func sendNotify(ctx context.Context, ch chan<- string) {
	fmt.Println("Bắt đầu gửi notify")
	select {
	case <-time.After(2 * time.Second):
		ch <- "ĐÃ GỬI THÔNG BÁO"
	case <-ctx.Done():
		fmt.Println("HỦY GỬI NOTIFY")
		return
	}

}

func updateDB(ctx context.Context, ch chan<- string) {
	fmt.Println("Bắt đầu updateDB")
	select {
	case <-time.After(1400 * time.Millisecond):
		ch <- "ĐÃ UPDATE DB"
	case <-ctx.Done():
		fmt.Println("HỦY UPDATE DB")
		return
	}
}

func ContextChannel() {
	chMail := make(chan string)
	chNotify := make(chan string)
	chDB := make(chan string)

	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	go sendMail(ctx, chMail)

	go sendNotify(ctx, chNotify)

	go updateDB(ctx, chDB)

	for i := 1; i <= 3; i++ {
		select {
		case data := <-chMail:
			fmt.Println("Nhận tiến trình: ", data)
		case data := <-chNotify:
			fmt.Println("Nhận tiến trình: ", data)
		case data := <-chDB:
			fmt.Println("Nhận tiến trình: ", data)
		case <-ctx.Done():
			fmt.Println("Timeoute , kết thúc tiến trình")
			return
		}
	}
}
