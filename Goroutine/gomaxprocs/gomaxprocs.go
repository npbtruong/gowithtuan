package gomaxprocs

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func heavyTask() {
	sum := 0
	for i := 0; i < 100e8; i++ {
		sum = sum + i
	}
	fmt.Println(sum)
}
func Gomaxprocs() {

	start := time.Now()

	runtime.GOMAXPROCS(runtime.NumCPU())
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Go(func() {
			heavyTask()
		})
	}

	wg.Wait()

	fmt.Println("Tổng thời gian: ", time.Since(start))
}
