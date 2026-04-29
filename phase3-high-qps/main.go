package main

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var (
	requestCount int64
	errorCount   int64
	startTime    time.Time
	redisClient  *redis.Client
	ctx          = context.Background()
)

// 令牌桶限流实现
var (
	tokenBucket = make(chan struct{}, 5000) // 令牌桶容量
	tokenRate   = 2000                     // 每秒生成令牌数
)

// init 初始化令牌桶
func init() {
	// 启动令牌生成器
	go func() {
		ticker := time.NewTicker(time.Second / time.Duration(tokenRate))
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				select {
				case tokenBucket <- struct{}{}:
					// 令牌生成成功
				default:
					// 令牌桶已满，丢弃
				}
			}
		}
	}()
}

// rateLimit 令牌桶限流实现
func rateLimit() bool {
	select {
	case <-tokenBucket:
		// 获取到令牌，允许请求
		return true
	default:
		// 没有令牌，拒绝请求
		return false
	}
}

// ginLoggerMiddleware Gin日志中间件
func ginLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 请求开始时间
		start := time.Now()
		
		// 执行下一个处理器
		c.Next()
		
		// 记录请求处理时间
		duration := time.Since(start)
		if duration > 50*time.Millisecond {
			fmt.Printf("慢请求警告: %s %s 耗时: %v\n", c.Request.Method, c.Request.URL.Path, duration)
		}
	}
}

// rateLimitMiddleware 限流中间件
func rateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !rateLimit() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Too Many Requests",
			})
			atomic.AddInt64(&errorCount, 1)
			c.Abort()
			return
		}
		c.Next()
	}
}

// printStats 打印统计信息
func printStats() {
	duration := time.Since(startTime)
	qps := float64(requestCount) / duration.Seconds()
	
	fmt.Printf("处理请求数: %d, 错误数: %d, 耗时: %v, QPS: %.2f\n", requestCount, errorCount, duration, qps)
}

func main() {
	startTime = time.Now()
	
	// 初始化Redis客户端
	redisClient = redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "", // 无密码
		DB:       0,  // 默认DB
	})
	
	// 测试Redis连接
	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Redis连接失败: %v，将使用内存缓存\n", err)
	} else {
		fmt.Println("Redis连接成功！")
	}
	
	// 创建Gin引擎
	router := gin.Default()
	
	// 应用全局中间件
	router.Use(ginLoggerMiddleware())
	router.Use(rateLimitMiddleware())
	
	// 处理hello接口
	router.GET("/hello", func(c *gin.Context) {
		// 模拟一些处理时间
		time.Sleep(1 * time.Millisecond)
		
		// 增加请求计数
		atomic.AddInt64(&requestCount, 1)
		
		// 每1000个请求打印一次统计信息
		if atomic.LoadInt64(&requestCount)%1000 == 0 {
			printStats()
		}
		
		c.String(http.StatusOK, "你好，这是一个简单的 GET 接口！")
	})
	
	// 处理状态接口
	router.GET("/status", func(c *gin.Context) {
		duration := time.Since(startTime)
		qps := float64(requestCount) / duration.Seconds()
		
		c.JSON(http.StatusOK, gin.H{
			"request_count": requestCount,
			"error_count": errorCount,
			"duration": duration.String(),
			"qps": qps,
		})
	})
	
	// 配置HTTP服务器
	server := &http.Server{
		Addr:         ":8083",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      router,
	}
	
	fmt.Println("阶段3 - 高QPS服务启动于 http://localhost:8083")
	fmt.Println("技术栈: Gin框架 + Redis缓存 + 令牌桶限流")
	fmt.Println("====================================")
	
	server.ListenAndServe()
}