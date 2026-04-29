package models

import "time"

// User 用户模型
type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RequestStats 请求统计模型
type RequestStats struct {
	ID        int       `json:"id"`
	Path      string    `json:"path"`
	Method    string    `json:"method"`
	Status    int       `json:"status"`
	Latency   int64     `json:"latency"` // 毫秒
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}

// CacheItem 缓存项模型
type CacheItem struct {
	Key        string      `json:"key"`
	Value      interface{} `json:"value"`
	Expiration int64       `json:"expiration"`
	CreatedAt  time.Time   `json:"created_at"`
}

// Event 事件模型
type Event struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp string      `json:"timestamp"`
}
