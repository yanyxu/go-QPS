package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"demo/common/config"
	"demo/common/proto"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type cacheService struct {
	proto.UnimplementedCacheServiceServer
	client *redis.Client
}

func (s *cacheService) GetCache(ctx context.Context, req *proto.GetCacheRequest) (*proto.GetCacheResponse, error) {
	val, err := s.client.Get(ctx, req.Key).Result()

	if err == redis.Nil {
		return &proto.GetCacheResponse{
			Code:    200,
			Message: "success",
			Found:   false,
		}, nil
	} else if err != nil {
		log.Printf("获取缓存失败: %v", err)
		return &proto.GetCacheResponse{
			Code:    500,
			Message: "服务器内部错误",
			Found:   false,
		}, nil
	}

	return &proto.GetCacheResponse{
		Code:    200,
		Message: "success",
		Value:   val,
		Found:   true,
	}, nil
}

func (s *cacheService) SetCache(ctx context.Context, req *proto.SetCacheRequest) (*proto.SetCacheResponse, error) {
	var err error
	if req.Expiration > 0 {
		err = s.client.Set(ctx, req.Key, req.Value, time.Duration(req.Expiration)*time.Second).Err()
	} else {
		err = s.client.Set(ctx, req.Key, req.Value, 0).Err()
	}

	if err != nil {
		log.Printf("设置缓存失败: %v", err)
		return &proto.SetCacheResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	return &proto.SetCacheResponse{
		Code:    200,
		Message: "success",
	}, nil
}

func (s *cacheService) DeleteCache(ctx context.Context, req *proto.DeleteCacheRequest) (*proto.DeleteCacheResponse, error) {
	err := s.client.Del(ctx, req.Key).Err()

	if err != nil {
		log.Printf("删除缓存失败: %v", err)
		return &proto.DeleteCacheResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	return &proto.DeleteCacheResponse{
		Code:    200,
		Message: "success",
	}, nil
}

func main() {
	// 加载配置
	config.LoadConfig()

	// 连接Redis
	client := redis.NewClient(&redis.Options{
		Addr:     config.AppConfig.GetRedisAddr(),
		Password: config.AppConfig.RedisPassword,
		DB:       config.AppConfig.RedisDB,
	})

	// 测试Redis连接
	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("Redis连接测试失败: %v", err)
	}

	// 创建gRPC服务器
	server := grpc.NewServer()
	proto.RegisterCacheServiceServer(server, &cacheService{client: client})

	// 监听端口
	addr := fmt.Sprintf(":%d", config.AppConfig.ServicePort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听端口失败: %v", err)
	}

	log.Printf("Cache服务启动于 %s", addr)
	if err := server.Serve(listener); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
