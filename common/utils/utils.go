package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NewResponse 创建新的响应
func NewResponse(code int, message string, data interface{}) *Response {
	return &Response{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// SuccessResponse 创建成功响应
func SuccessResponse(data interface{}) *Response {
	return NewResponse(200, "success", data)
}

// ErrorResponse 创建错误响应
func ErrorResponse(code int, message string) *Response {
	return NewResponse(code, message, nil)
}

// JSONEncode 编码JSON
func JSONEncode(v interface{}) string {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("JSON编码失败: %v", err)
		return ""
	}
	return string(data)
}

// JSONDecode 解码JSON
func JSONDecode(data string, v interface{}) error {
	return json.Unmarshal([]byte(data), v)
}

// GenerateTraceID 生成追踪ID
func GenerateTraceID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), time.Now().Unix())
}

// GetCurrentTime 获取当前时间
func GetCurrentTime() time.Time {
	return time.Now()
}

// FormatTime 格式化时间
func FormatTime(t time.Time) string {
	return t.Format(time.RFC3339)
}
