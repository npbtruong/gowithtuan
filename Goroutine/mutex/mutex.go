package mutex

import (
	"fmt"
	"sync"
)

func Mutex() {
	token := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 1; i <= 1000; i++ {
		wg.Go(func() {
			mu.Lock()
			token++
			mu.Unlock()
		})
	}

	wg.Wait()
	fmt.Println(token)
}
