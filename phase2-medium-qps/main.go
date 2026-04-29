package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

var (
	requestCount int64
	errorCount   int64
	startTime    time.Time
	ctx          = context.Background()
)

// 数据库连接池
var (
	mysqlDB       *sql.DB
	mysqlPoolSize = 100
)

// Redis连接池
var (
	redisClient   *redis.Client
	redisPoolSize = 50
)

// HTTP客户端连接池
var (
	httpClient   *http.Client
	httpPoolSize = 100
)

// 内存缓存实现
type CacheItem struct {
	Value      interface{}
	Expiration int64
}

type MemoryCache struct {
	items map[string]*CacheItem
	mu    sync.RWMutex
}

// LRU缓存实现
type LRUNode struct {
	key   string
	value interface{}
	prev  *LRUNode
	next  *LRUNode
}

type LRUCache struct {
	capacity int
	items    map[string]*LRUNode
	head     *LRUNode
	tail     *LRUNode
	mu       sync.RWMutex
}

var (
	cache      *MemoryCache
	cacheSize  = 1000
	defaultTTL = 5 * time.Minute

	lruCache      *LRUCache
	lruCapacity   = 500
	lruDefaultTTL = 5 * time.Minute
)

// 令牌桶限流实现
var (
	tokenBucket = make(chan struct{}, 1000) // 令牌桶容量
	tokenRate   = 500                       // 每秒生成令牌数
)

// init 初始化连接池、缓存和令牌桶
func init() {
	// 初始化数据库连接池
	initMySQLPool()

	// 初始化Redis连接池
	initRedisPool()

	// 初始化HTTP客户端连接池
	initHTTPClientPool()

	// 初始化内存缓存
	initMemoryCache()

	// 初始化LRU缓存
	initLRUCache()

	// 启动令牌生成器
	go func() {
		ticker := time.NewTicker(time.Second / time.Duration(tokenRate))
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				select {
				case tokenBucket <- struct{}{}:
				default:
				}
			}
		}
	}()
}

// initMySQLPool 初始化MySQL连接池
func initMySQLPool() {
	dsn := "root:password@tcp(localhost:3306)/demo?parseTime=true&loc=Local&charset=utf8mb4"

	var err error
	mysqlDB, err = sql.Open("mysql", dsn)
	if err != nil {
		fmt.Printf("MySQL连接池初始化失败: %v\n", err)
		return
	}

	mysqlDB.SetMaxOpenConns(mysqlPoolSize)
	mysqlDB.SetMaxIdleConns(10)
	mysqlDB.SetConnMaxLifetime(5 * time.Minute)
	mysqlDB.SetConnMaxIdleTime(2 * time.Minute)

	if err := mysqlDB.Ping(); err != nil {
		fmt.Printf("MySQL连接测试失败: %v\n", err)
	} else {
		fmt.Printf("MySQL连接池初始化成功，池大小: %d\n", mysqlPoolSize)
	}
}

// initRedisPool 初始化Redis连接池
func initRedisPool() {
	redisClient = redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           0,
		PoolSize:     redisPoolSize,
		MinIdleConns: 10,
		PoolTimeout:  4 * time.Second,
	})

	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Redis连接池初始化失败: %v\n", err)
	} else {
		fmt.Printf("Redis连接池初始化成功，池大小: %d\n", redisPoolSize)
	}
}

// initHTTPClientPool 初始化HTTP客户端连接池
func initHTTPClientPool() {
	transport := &http.Transport{
		MaxIdleConns:        httpPoolSize,
		MaxIdleConnsPerHost: httpPoolSize,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
	}

	httpClient = &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	fmt.Printf("HTTP客户端连接池初始化成功，池大小: %d\n", httpPoolSize)
}

// initMemoryCache 初始化内存缓存
func initMemoryCache() {
	cache = &MemoryCache{
		items: make(map[string]*CacheItem, cacheSize),
	}

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			cache.cleanupExpired()
		}
	}()

	fmt.Printf("内存缓存初始化成功，缓存大小: %d\n", cacheSize)
}

// Get 从缓存中获取值
func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, found := c.items[key]
	if !found {
		return nil, false
	}

	if time.Now().UnixNano() > item.Expiration {
		return nil, false
	}

	return item.Value, true
}

// Set 设置缓存值
func (c *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	expiration := time.Now().Add(ttl).UnixNano()
	c.items[key] = &CacheItem{
		Value:      value,
		Expiration: expiration,
	}
}

// Delete 删除缓存值
func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
}

// cleanupExpired 清理过期的缓存项
func (c *MemoryCache) cleanupExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now().UnixNano()
	for key, item := range c.items {
		if now > item.Expiration {
			delete(c.items, key)
		}
	}
}

// Size 获取缓存大小
func (c *MemoryCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// initLRUCache 初始化LRU缓存
func initLRUCache() {
	lruCache = &LRUCache{
		capacity: lruCapacity,
		items:    make(map[string]*LRUNode),
		head:     &LRUNode{},
		tail:     &LRUNode{},
	}

	lruCache.head.next = lruCache.tail
	lruCache.tail.prev = lruCache.head

	fmt.Printf("LRU缓存初始化成功，容量: %d\n", lruCapacity)
}

// Get 从LRU缓存中获取值
func (l *LRUCache) Get(key string) (interface{}, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if node, found := l.items[key]; found {
		l.moveToHead(node)
		return node.value, true
	}

	return nil, false
}

// Set 设置LRU缓存值
func (l *LRUCache) Set(key string, value interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if node, found := l.items[key]; found {
		node.value = value
		l.moveToHead(node)
		return
	}

	node := &LRUNode{
		key:   key,
		value: value,
	}

	l.items[key] = node
	l.addToHead(node)

	if len(l.items) > l.capacity {
		l.removeTail()
	}
}

// Delete 删除LRU缓存值
func (l *LRUCache) Delete(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if node, found := l.items[key]; found {
		l.removeNode(node)
		delete(l.items, key)
	}
}

// Size 获取LRU缓存大小
func (l *LRUCache) Size() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.items)
}

// addToHead 将节点添加到头部
func (l *LRUCache) addToHead(node *LRUNode) {
	node.prev = l.head
	node.next = l.head.next

	l.head.next.prev = node
	l.head.next = node
}

// removeNode 移除节点
func (l *LRUCache) removeNode(node *LRUNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

// moveToHead 将节点移动到头部
func (l *LRUCache) moveToHead(node *LRUNode) {
	l.removeNode(node)
	l.addToHead(node)
}

// removeTail 移除尾部节点
func (l *LRUCache) removeTail() {
	node := l.tail.prev
	l.removeNode(node)
	delete(l.items, node.key)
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

// applyMiddleware 应用中间件
func applyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 请求开始时间
		start := time.Now()

		// 限流中间件
		if !rateLimit() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			atomic.AddInt64(&errorCount, 1)
			return
		}

		// 执行下一个处理器
		next.ServeHTTP(w, r)

		// 记录请求处理时间
		duration := time.Since(start)
		if duration > 50*time.Millisecond {
			fmt.Printf("慢请求警告: %s %s 耗时: %v\n", r.Method, r.URL.Path, duration)
		}
	})
}

// setupRouter 设置路由
func setupRouter() http.Handler {
	mux := http.NewServeMux()

	// 应用中间件
	handler := applyMiddleware(mux)

	// 处理hello接口
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		// 模拟一些处理时间
		time.Sleep(1 * time.Millisecond)

		// 增加请求计数
		atomic.AddInt64(&requestCount, 1)

		// 演示缓存使用
		cacheKey := "hello_response"
		if cachedValue, found := cache.Get(cacheKey); found {
			fmt.Fprintf(w, "缓存响应: %v", cachedValue)
		} else {
			response := "你好，这是一个简单的 GET 接口！"
			cache.Set(cacheKey, response, defaultTTL)
			fmt.Fprintf(w, "%s", response)
		}

		// 演示LRU缓存使用
		lruCache.Set("request_"+r.URL.Path, time.Now().Format("2006-01-02 15:04:05"))

		// 每1000个请求打印一次统计信息
		if atomic.LoadInt64(&requestCount)%1000 == 0 {
			printStats()
		}
	})

	// 处理状态接口
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		duration := time.Since(startTime)
		qps := float64(requestCount) / duration.Seconds()

		fmt.Fprintf(w, "处理请求数: %d, 错误数: %d, 耗时: %v, QPS: %.2f\n", requestCount, errorCount, duration, qps)
		fmt.Fprintf(w, "内存缓存大小: %d, LRU缓存大小: %d\n", cache.Size(), lruCache.Size())
	})

	return handler
}

// printStats 打印统计信息
func printStats() {
	duration := time.Since(startTime)
	qps := float64(requestCount) / duration.Seconds()

	fmt.Printf("处理请求数: %d, 错误数: %d, 耗时: %v, QPS: %.2f\n", requestCount, errorCount, duration, qps)
}

func main() {
	startTime = time.Now()

	// 配置HTTP服务器
	server := &http.Server{
		Addr:         ":8082",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      setupRouter(),
	}

	fmt.Println("阶段2 - 中QPS服务启动于 http://localhost:8082")
	fmt.Println("技术栈: 标准库 net/http + 中间件 + 令牌桶限流")
	fmt.Println("新增功能: MySQL连接池 + Redis连接池 + HTTP客户端连接池 + 内存缓存 + LRU缓存")
	fmt.Println("====================================")

	server.ListenAndServe()
}
