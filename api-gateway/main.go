package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"demo/common/config"
	"demo/common/proto"
	"demo/common/utils"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

// 服务客户端
var (
	userClient  proto.UserServiceClient
	statsClient proto.StatsServiceClient
	cacheClient proto.CacheServiceClient
)

// 初始化gRPC客户端
func initGRPCClients() error {
	// 连接User服务
	userConn, err := grpc.Dial("localhost:8081", grpc.WithInsecure())
	if err != nil {
		return fmt.Errorf("连接User服务失败: %v", err)
	}
	userClient = proto.NewUserServiceClient(userConn)

	// 连接Stats服务
	statsConn, err := grpc.Dial("localhost:8082", grpc.WithInsecure())
	if err != nil {
		return fmt.Errorf("连接Stats服务失败: %v", err)
	}
	statsClient = proto.NewStatsServiceClient(statsConn)

	// 连接Cache服务
	cacheConn, err := grpc.Dial("localhost:8083", grpc.WithInsecure())
	if err != nil {
		return fmt.Errorf("连接Cache服务失败: %v", err)
	}
	cacheClient = proto.NewCacheServiceClient(cacheConn)

	return nil
}

// 记录请求中间件
func recordRequestMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		latency := time.Since(start).Milliseconds()

		go func() {
			_, err := statsClient.RecordRequest(context.Background(), &proto.RecordRequestRequest{
				Path:      c.Request.URL.Path,
				Method:    c.Request.Method,
				Status:    int32(c.Writer.Status()),
				Latency:   latency,
				Ip:        c.ClientIP(),
				UserAgent: c.Request.UserAgent(),
			})
			if err != nil {
				log.Printf("记录请求失败: %v", err)
			}
		}()
	}
}

// 缓存中间件
func cacheMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成缓存键
		cacheKey := fmt.Sprintf("%s:%s", c.Request.Method, c.Request.URL.Path)

		// 尝试从缓存获取
		resp, err := cacheClient.GetCache(context.Background(), &proto.GetCacheRequest{Key: cacheKey})
		if err == nil && resp.Found {
			c.Header("X-Cache", "HIT")
			c.JSON(http.StatusOK, utils.JSONDecode(resp.Value, &map[string]interface{}{}))
			c.Abort()
			return
		}

		c.Header("X-Cache", "MISS")
		c.Next()

		// 缓存响应
		if c.Writer.Status() == http.StatusOK {
			// 这里简化处理，实际应该从响应体中获取数据
			go func() {
				_, err := cacheClient.SetCache(context.Background(), &proto.SetCacheRequest{
					Key:        cacheKey,
					Value:      "{\"code\": 200, \"message\": \"success\"}",
					Expiration: 60, // 60秒
				})
				if err != nil {
					log.Printf("缓存响应失败: %v", err)
				}
			}()
		}
	}
}

func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化gRPC客户端
	if err := initGRPCClients(); err != nil {
		log.Fatalf("初始化gRPC客户端失败: %v", err)
	}

	// 创建Gin引擎
	router := gin.Default()

	// 应用中间件
	router.Use(recordRequestMiddleware())
	router.Use(cacheMiddleware())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, utils.SuccessResponse(gin.H{
			"status":  "ok",
			"service": config.AppConfig.ServiceName,
			"time":    time.Now().Format(time.RFC3339),
		}))
	})

	// 用户相关接口
	userGroup := router.Group("/api/users")
	{
		userGroup.GET("/:id", func(c *gin.Context) {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.JSON(http.StatusBadRequest, utils.ErrorResponse(400, "无效的用户ID"))
				return
			}

			resp, err := userClient.GetUser(context.Background(), &proto.GetUserRequest{Id: int32(id)})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "获取用户失败"))
				return
			}

			if resp.Code != 200 {
				c.JSON(http.StatusNotFound, utils.ErrorResponse(int(resp.Code), resp.Message))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(resp.User))
		})

		userGroup.POST("", func(c *gin.Context) {
			var req struct {
				Username string `json:"username" binding:"required"`
				Email    string `json:"email" binding:"required,email"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, utils.ErrorResponse(400, "无效的请求参数"))
				return
			}

			resp, err := userClient.CreateUser(context.Background(), &proto.CreateUserRequest{
				Username: req.Username,
				Email:    req.Email,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "创建用户失败"))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(resp.User))
		})

		userGroup.PUT("/:id", func(c *gin.Context) {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.JSON(http.StatusBadRequest, utils.ErrorResponse(400, "无效的用户ID"))
				return
			}

			var req struct {
				Username string `json:"username" binding:"required"`
				Email    string `json:"email" binding:"required,email"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, utils.ErrorResponse(400, "无效的请求参数"))
				return
			}

			resp, err := userClient.UpdateUser(context.Background(), &proto.UpdateUserRequest{
				Id:       int32(id),
				Username: req.Username,
				Email:    req.Email,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "更新用户失败"))
				return
			}

			if resp.Code != 200 {
				c.JSON(http.StatusNotFound, utils.ErrorResponse(int(resp.Code), resp.Message))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(resp.User))
		})

		userGroup.DELETE("/:id", func(c *gin.Context) {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.JSON(http.StatusBadRequest, utils.ErrorResponse(400, "无效的用户ID"))
				return
			}

			resp, err := userClient.DeleteUser(context.Background(), &proto.DeleteUserRequest{Id: int32(id)})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "删除用户失败"))
				return
			}

			if resp.Code != 200 {
				c.JSON(http.StatusNotFound, utils.ErrorResponse(int(resp.Code), resp.Message))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(nil))
		})
	}

	// 统计相关接口
	statsGroup := router.Group("/api/stats")
	{
		statsGroup.GET("", func(c *gin.Context) {
			path := c.Query("path")
			startTime := time.Now().Add(-24 * time.Hour).UnixMilli()
			endTime := time.Now().UnixMilli()

			resp, err := statsClient.GetStats(context.Background(), &proto.GetStatsRequest{
				Path:      path,
				StartTime: startTime,
				EndTime:   endTime,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "获取统计数据失败"))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(resp.Stats))
		})
	}

	// 缓存相关接口
	cacheGroup := router.Group("/api/cache")
	{
		cacheGroup.GET("/:key", func(c *gin.Context) {
			key := c.Param("key")

			resp, err := cacheClient.GetCache(context.Background(), &proto.GetCacheRequest{Key: key})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "获取缓存失败"))
				return
			}

			if !resp.Found {
				c.JSON(http.StatusNotFound, utils.ErrorResponse(404, "缓存不存在"))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(gin.H{
				"key":   key,
				"value": resp.Value,
			}))
		})

		cacheGroup.POST("", func(c *gin.Context) {
			var req struct {
				Key        string `json:"key" binding:"required"`
				Value      string `json:"value" binding:"required"`
				Expiration int64  `json:"expiration"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, utils.ErrorResponse(400, "无效的请求参数"))
				return
			}

			_, err := cacheClient.SetCache(context.Background(), &proto.SetCacheRequest{
				Key:        req.Key,
				Value:      req.Value,
				Expiration: req.Expiration,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "设置缓存失败"))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(nil))
		})

		cacheGroup.DELETE("/:key", func(c *gin.Context) {
			key := c.Param("key")

			_, err := cacheClient.DeleteCache(context.Background(), &proto.DeleteCacheRequest{Key: key})
			if err != nil {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse(500, "删除缓存失败"))
				return
			}

			c.JSON(http.StatusOK, utils.SuccessResponse(nil))
		})
	}

	// 配置HTTP服务器
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", config.AppConfig.ServicePort),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      router,
	}

	log.Printf("API Gateway启动于 http://localhost:%d", config.AppConfig.ServicePort)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
