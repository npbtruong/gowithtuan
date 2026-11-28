package channel

import (
	"fmt"
	"sync"
	"time"
)

func Channel() {
	var wg sync.WaitGroup

	// channel không buffer bắt buộc đủ 2 go routine 1 cái gửi 1 cái nhận
	// bản thân main cũng là 1 go routine , mỗi lần gửi nhận chỉ 1 giá trị xong lần gửi nhận này mới tới lân kế
	// Ai tới trước thì phải đứng chờ người kia:
	// - Sender gửi trước  -> sender bị block, chờ tới khi receiver nhận -> cả 2 chạy tiếp
	// - Receiver nhận trước -> receiver bị block, chờ tới khi sender gửi -> cả 2 chạy tiếp

	channel := make(chan int)

	//sender
	wg.Go(func() {
		channel <- 1
		channel <- 2
		channel <- 3
		channel <- 4 // deadlock ở đây go routine này ko được kết thúc nếu bên dưới không nhận
	})

	//receiver
	wg.Go(func() {
		fmt.Println(<-channel)
	})

	fmt.Println(<-channel)

	time.Sleep(1 * time.Second)

	wg.Go(func() {
		fmt.Println(<-channel)
	})

	fmt.Println(<-channel)
	wg.Wait()

	channelB := make(chan string)

	go func() {
		defer close(channelB)
		channelB <- "HAHA"
		channelB <- "HIHI"

	}()

	for value := range channelB {
		fmt.Println(value)
	}

	fmt.Println("Kết Thúc")
}

func ChannelBuffer() {
	// Channel có buffer = cái KỆ có N ngăn, vào trước ra trước (FIFO)
	// - Gửi (ke <- x): kệ còn chỗ -> bỏ vào rồi đi tiếp luôn, KHÔNG cần ai đứng nhận
	//                  kệ ĐẦY     -> đứng chờ tới khi có người lấy bớt
	// - Nhận (<-ke):   kệ có hàng -> lấy ra rồi đi tiếp
	//                  kệ TRỐNG   -> đứng chờ tới khi có người bỏ vào
	// So với không buffer: không buffer = kệ 0 ngăn -> phải đưa tận tay, 2 bên gặp nhau mới xong

	// ===== VD1: chỉ có 1 goroutine (main) vẫn gửi/nhận được =====
	// (không buffer mà làm vậy là deadlock ngay dòng gửi đầu tiên)
	fmt.Println("=== VD1: kệ 2 ngăn, chỉ có main ===")
	ke := make(chan int, 2) // kệ 2 ngăn

	ke <- 1 // kệ trống -> bỏ vào, đi tiếp
	fmt.Printf("Bỏ 1 vào kệ -> kệ đang có %d/%d\n", len(ke), cap(ke))

	ke <- 2 // kệ còn 1 chỗ -> bỏ vào, đi tiếp
	fmt.Printf("Bỏ 2 vào kệ -> kệ đang có %d/%d (ĐẦY)\n", len(ke), cap(ke))

	// ke <- 3 // kệ đầy + không ai lấy -> main đứng chờ mãi -> deadlock tức không được bỏ vào thêm nếu ko có lấy ra thêm

	fmt.Println("Lấy ra:", <-ke) // 1 (vào trước ra trước)
	fmt.Println("Lấy ra:", <-ke) // 2
	fmt.Printf("Kệ đang có %d/%d (TRỐNG)\n", len(ke), cap(ke))

	//fmt.Println(<-ke)

	// <-ke // kệ trống + không ai bỏ vào -> main đứng chờ mãi -> deadlock tức ko được lấy ra thêm nếu ko bỏ vào thêm

	// ===== VD2: người bỏ nhanh, người lấy chậm =====
	fmt.Println("\n=== VD2: kệ đầy thì người bỏ phải đứng chờ ===")
	ke2 := make(chan int, 2) // kệ 2 ngăn
	var wg sync.WaitGroup
	wg.Go(func() {
		time.Sleep(1 * time.Second)
		ke <- 99

	})
	// Người bỏ hàng (sender): muốn bỏ 4 món
	wg.Go(func() {
		defer close(ke2) // bỏ xong hết thì đóng kệ, báo cho người lấy biết "hết hàng"
		for i := 1; i <= 4; i++ {
			fmt.Printf("    [Bỏ] chuẩn bị bỏ %d\n", i)
			ke2 <- i // kệ đầy thì đứng chờ ở dòng này
			fmt.Printf("    [Bỏ] đã bỏ %d\n", i)
		}
	})
	fmt.Println(<-ke)//block 1 giây vì kệ đang trống
	// Main chưa lấy gì, ngủ 1 giây -> người bỏ bỏ được 1, 2 (đầy kệ) rồi KẸT ở món 3
	time.Sleep(1 * time.Second)
	fmt.Println("--- main bắt đầu lấy ---")

	// Người lấy hàng (receiver) = main, lấy chậm (0.5 giây / món)
	// Mỗi lần lấy 1 món -> kệ trống 1 chỗ -> người bỏ được bỏ tiếp
	for v := range ke2 { // range tự dừng khi kệ đã đóng VÀ đã lấy hết
		fmt.Printf("[Lấy] lấy được %d\n", v)
		time.Sleep(500 * time.Millisecond)
	}
	
	wg.Wait()
	fmt.Println("Kết thúc")
}
