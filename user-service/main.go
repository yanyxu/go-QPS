package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"time"

	"demo/common/config"
	"demo/common/models"
	"demo/common/proto"

	_ "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc"
)

type userService struct {
	proto.UnimplementedUserServiceServer
	db *sql.DB
}

func (s *userService) GetUser(ctx context.Context, req *proto.GetUserRequest) (*proto.GetUserResponse, error) {
	var user models.User
	err := s.db.QueryRow("SELECT id, username, email, created_at, updated_at FROM users WHERE id = ?", req.Id).Scan(
		&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return &proto.GetUserResponse{
				Code:    404,
				Message: "用户不存在",
			}, nil
		}
		log.Printf("查询用户失败: %v", err)
		return &proto.GetUserResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	return &proto.GetUserResponse{
		Code:    200,
		Message: "success",
		User: &proto.User{
			Id:        int32(user.ID),
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *userService) CreateUser(ctx context.Context, req *proto.CreateUserRequest) (*proto.CreateUserResponse, error) {
	result, err := s.db.Exec(
		"INSERT INTO users (username, email, created_at, updated_at) VALUES (?, ?, ?, ?)",
		req.Username, req.Email, time.Now(), time.Now(),
	)

	if err != nil {
		log.Printf("创建用户失败: %v", err)
		return &proto.CreateUserResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("获取插入ID失败: %v", err)
		return &proto.CreateUserResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	return &proto.CreateUserResponse{
		Code:    200,
		Message: "success",
		User: &proto.User{
			Id:        int32(id),
			Username:  req.Username,
			Email:     req.Email,
			CreatedAt: time.Now().Format(time.RFC3339),
			UpdatedAt: time.Now().Format(time.RFC3339),
		},
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, req *proto.UpdateUserRequest) (*proto.UpdateUserResponse, error) {
	result, err := s.db.Exec(
		"UPDATE users SET username = ?, email = ?, updated_at = ? WHERE id = ?",
		req.Username, req.Email, time.Now(), req.Id,
	)

	if err != nil {
		log.Printf("更新用户失败: %v", err)
		return &proto.UpdateUserResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("获取影响行数失败: %v", err)
		return &proto.UpdateUserResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	if affected == 0 {
		return &proto.UpdateUserResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}

	return &proto.UpdateUserResponse{
		Code:    200,
		Message: "success",
		User: &proto.User{
			Id:        req.Id,
			Username:  req.Username,
			Email:     req.Email,
			CreatedAt: time.Now().Format(time.RFC3339),
			UpdatedAt: time.Now().Format(time.RFC3339),
		},
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, req *proto.DeleteUserRequest) (*proto.DeleteUserResponse, error) {
	result, err := s.db.Exec("DELETE FROM users WHERE id = ?", req.Id)

	if err != nil {
		log.Printf("删除用户失败: %v", err)
		return &proto.DeleteUserResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("获取影响行数失败: %v", err)
		return &proto.DeleteUserResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	if affected == 0 {
		return &proto.DeleteUserResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}

	return &proto.DeleteUserResponse{
		Code:    200,
		Message: "success",
	}, nil
}

func initDatabase(db *sql.DB) error {
	// 创建用户表
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL UNIQUE,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	)
	`)

	if err != nil {
		return fmt.Errorf("创建用户表失败: %v", err)
	}

	return nil
}

func main() {
	// 加载配置
	config.LoadConfig()

	// 连接数据库
	db, err := sql.Open("mysql", config.AppConfig.GetMySQLDSN())
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	// 测试数据库连接
	if err := db.Ping(); err != nil {
		log.Fatalf("数据库连接测试失败: %v", err)
	}

	// 初始化数据库
	if err := initDatabase(db); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 创建gRPC服务器
	server := grpc.NewServer()
	proto.RegisterUserServiceServer(server, &userService{db: db})

	// 监听端口
	addr := fmt.Sprintf(":%d", config.AppConfig.ServicePort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听端口失败: %v", err)
	}

	log.Printf("User服务启动于 %s", addr)
	if err := server.Serve(listener); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
