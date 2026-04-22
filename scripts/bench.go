//go:build ignore

package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

func main() {
	const N = 1000
	const url = "http://localhost:8080/api/v1/ping"

	var wg sync.WaitGroup
	start := time.Now()

	for i := 1; i <= N; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			t := time.Now()
			resp, err := http.Get(url)
			if err != nil {
				fmt.Printf("[%d] 请求失败: %v\n", id, err)
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("[%d] 耗时 %v 响应 %s\n", id, time.Since(t), string(body))
		}(i)
	}

	wg.Wait()
	fmt.Printf("\n总耗时: %v\n", time.Since(start))
}
