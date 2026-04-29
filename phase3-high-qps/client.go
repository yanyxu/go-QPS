package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	// 并发请求数
	concurrency := 200
	// 每个并发执行的请求数
	requestsPerWorker := 500
	// 总请求数
	totalRequests := concurrency * requestsPerWorker

	fmt.Printf("开始发送 %d 个请求，并发数: %d\n", totalRequests, concurrency)

	// 等待组，用于等待所有请求完成
	var wg sync.WaitGroup
	// 记录开始时间
	startTime := time.Now()
	// 成功和失败的请求计数
	var successCount, failureCount int
	// 互斥锁，用于保护计数变量
	var mu sync.Mutex

	// 启动多个goroutine并发发送请求
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			// 创建HTTP客户端
			client := &http.Client{
				Timeout: 10 * time.Second,
			}
			
			for j := 0; j < requestsPerWorker; j++ {
				// 发送GET请求
				resp, err := client.Get("http://localhost:8083/hello")
				
				// 记录结果
				mu.Lock()
				if err != nil {
					failureCount++
				} else {
					successCount++
					resp.Body.Close()
				}
				mu.Unlock()
			}
		}(i)
	}

	// 等待所有请求完成
	wg.Wait()
	
	// 计算总耗时
	duration := time.Since(startTime)
	// 计算QPS
	qps := float64(totalRequests) / duration.Seconds()

	// 打印结果
	fmt.Printf("\n测试完成！\n")
	fmt.Printf("总请求数: %d\n", totalRequests)
	fmt.Printf("成功请求数: %d\n", successCount)
	fmt.Printf("失败请求数: %d\n", failureCount)
	fmt.Printf("总耗时: %v\n", duration)
	fmt.Printf("QPS: %.2f\n", qps)
}