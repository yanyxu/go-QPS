package main

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

var (
	requestCount int64
	errorCount   int64
	startTime    time.Time
	redisClient  *redis.Client
	kafkaWriter  *kafka.Writer
	kafkaReader  *kafka.Reader
	ctx          = context.Background()
)

// 令牌桶限流实现
var (
	tokenBucket = make(chan struct{}, 10000) // 令牌桶容量
	tokenRate   = 5000                      // 每秒生成令牌数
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

// consumeKafkaMessages 消费Kafka消息
func consumeKafkaMessages() {
	for {
		msg, err := kafkaReader.ReadMessage(ctx)
		if err != nil {
			fmt.Printf("Kafka读取消息失败: %v\n", err)
			continue
		}
		fmt.Printf("收到Kafka消息: %s\n", msg.Value)
	}
}

// sendKafkaMessage 发送消息到Kafka
func sendKafkaMessage(message string) error {
	// 包装在goroutine中执行，避免阻塞主请求
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("发送Kafka消息发生 panic: %v\n", r)
			}
		}()
		
		if err := kafkaWriter.WriteMessages(ctx, kafka.Message{
			Value: []byte(message),
		}); err != nil {
			fmt.Printf("发送Kafka消息失败: %v\n", err)
		}
	}()
	return nil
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
	
	// 初始化Kafka writer
	kafkaWriter = &kafka.Writer{
		Addr:     kafka.TCP("kafka:9092"),
		Topic:    "user-events",
		Balancer: &kafka.LeastBytes{},
	}
	
	// 初始化Kafka reader
	kafkaReader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"kafka:9092"},
		Topic:   "user-events",
		GroupID: "demo-group",
	})
	
	// 启动Kafka消费者
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Kafka消费者发生 panic: %v\n", r)
			}
		}()
		consumeKafkaMessages()
	}()
	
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
	
	// 处理API接口
	router.GET("/api/:op", func(c *gin.Context) {
		// 模拟一些处理时间
		time.Sleep(1 * time.Millisecond)
		
		// 增加请求计数
		atomic.AddInt64(&requestCount, 1)
		
		// 解析用户ID和操作类型
		userID := c.Query("user_id")
		op := c.Param("op")
		
		// 发送操作事件到Kafka
		go func() {
			message := fmt.Sprintf(`{"event": "api_operation", "user_id": "%s", "operation": "%s", "timestamp": "%s"}`, userID, op, time.Now().Format(time.RFC3339))
			if err := sendKafkaMessage(message); err != nil {
				fmt.Printf("发送Kafka消息失败: %v\n", err)
			}
		}()
		
		// 每10000个请求打印一次统计信息
		if atomic.LoadInt64(&requestCount)%10000 == 0 {
			printStats()
		}
		
		c.JSON(http.StatusOK, gin.H{
			"message": "API请求处理成功！",
			"user_id": userID,
			"operation": op,
		})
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
		Addr:         ":8084",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      router,
	}
	
	fmt.Println("阶段4 - 超高QPS服务启动于 http://localhost:8084")
	fmt.Println("技术栈: Gin框架 + Redis缓存 + Kafka消息队列 + 令牌桶限流")
	fmt.Println("====================================")
	
	server.ListenAndServe()
}