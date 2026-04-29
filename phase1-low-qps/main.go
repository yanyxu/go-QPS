package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

var (
	requestCount int64
	startTime    time.Time
)

func main() {
	startTime = time.Now()
	
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		// 模拟一些处理时间
		time.Sleep(1 * time.Millisecond)
		
		// 增加请求计数
		atomic.AddInt64(&requestCount, 1)
		
		// 每1000个请求打印一次统计信息
		if atomic.LoadInt64(&requestCount)%1000 == 0 {
			duration := time.Since(startTime)
			qps := float64(requestCount) / duration.Seconds()
			fmt.Printf("处理请求数: %d, 耗时: %v, QPS: %.2f\n", requestCount, duration, qps)
		}
		
		fmt.Fprintf(w, "你好，这是一个简单的 GET 接口！")
	})

	http.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		duration := time.Since(startTime)
		qps := float64(requestCount) / duration.Seconds()
		fmt.Fprintf(w, "处理请求数: %d, 耗时: %v, QPS: %.2f\n", requestCount, duration, qps)
	})

	// 配置HTTP服务器
	server := &http.Server{
		Addr:         ":8081",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	fmt.Println("阶段1 - 低QPS服务启动于 http://localhost:8081")
	fmt.Println("技术栈: 标准库 net/http")
	fmt.Println("====================================")

	server.ListenAndServe()
}