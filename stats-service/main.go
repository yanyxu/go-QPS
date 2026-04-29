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

type statsService struct {
	proto.UnimplementedStatsServiceServer
	db *sql.DB
}

func (s *statsService) RecordRequest(ctx context.Context, req *proto.RecordRequestRequest) (*proto.RecordRequestResponse, error) {
	_, err := s.db.Exec(
		"INSERT INTO request_stats (path, method, status, latency, ip, user_agent, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		req.Path, req.Method, req.Status, req.Latency, req.Ip, req.UserAgent, time.Now(),
	)

	if err != nil {
		log.Printf("记录请求失败: %v", err)
		return &proto.RecordRequestResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	return &proto.RecordRequestResponse{
		Code:    200,
		Message: "success",
	}, nil
}

func (s *statsService) GetStats(ctx context.Context, req *proto.GetStatsRequest) (*proto.GetStatsResponse, error) {
	var rows *sql.Rows
	var err error

	if req.Path != "" {
		rows, err = s.db.Query(
			"SELECT id, path, method, status, latency, ip, user_agent, created_at FROM request_stats WHERE path = ? AND created_at BETWEEN ? AND ? ORDER BY created_at DESC",
			req.Path, time.Unix(req.StartTime/1000, 0), time.Unix(req.EndTime/1000, 0),
		)
	} else {
		rows, err = s.db.Query(
			"SELECT id, path, method, status, latency, ip, user_agent, created_at FROM request_stats WHERE created_at BETWEEN ? AND ? ORDER BY created_at DESC",
			time.Unix(req.StartTime/1000, 0), time.Unix(req.EndTime/1000, 0),
		)
	}

	if err != nil {
		log.Printf("查询统计数据失败: %v", err)
		return &proto.GetStatsResponse{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}
	defer rows.Close()

	var stats []*proto.RequestStats
	for rows.Next() {
		var stat models.RequestStats
		if err := rows.Scan(
			&stat.ID, &stat.Path, &stat.Method, &stat.Status, &stat.Latency, &stat.IP, &stat.UserAgent, &stat.CreatedAt,
		); err != nil {
			log.Printf("扫描统计数据失败: %v", err)
			continue
		}

		stats = append(stats, &proto.RequestStats{
			Id:        int32(stat.ID),
			Path:      stat.Path,
			Method:    stat.Method,
			Status:    int32(stat.Status),
			Latency:   stat.Latency,
			Ip:        stat.IP,
			UserAgent: stat.UserAgent,
			CreatedAt: stat.CreatedAt.Format(time.RFC3339),
		})
	}

	return &proto.GetStatsResponse{
		Code:    200,
		Message: "success",
		Stats:   stats,
	}, nil
}

func initDatabase(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS request_stats (
		id INT AUTO_INCREMENT PRIMARY KEY,
		path VARCHAR(255) NOT NULL,
		method VARCHAR(10) NOT NULL,
		status INT NOT NULL,
		latency BIGINT NOT NULL,
		ip VARCHAR(50) NOT NULL,
		user_agent VARCHAR(255) NOT NULL,
		created_at DATETIME NOT NULL
	)
	`)

	if err != nil {
		return fmt.Errorf("创建请求统计表失败: %v", err)
	}

	_, err = db.Exec("CREATE INDEX IF NOT EXISTS idx_request_stats_created_at ON request_stats(created_at)")
	if err != nil {
		return fmt.Errorf("创建索引失败: %v", err)
	}

	_, err = db.Exec("CREATE INDEX IF NOT EXISTS idx_request_stats_path ON request_stats(path)")
	if err != nil {
		return fmt.Errorf("创建索引失败: %v", err)
	}

	return nil
}

func main() {
	config.LoadConfig()

	db, err := sql.Open("mysql", config.AppConfig.GetMySQLDSN())
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("数据库连接测试失败: %v", err)
	}

	if err := initDatabase(db); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	server := grpc.NewServer()
	proto.RegisterStatsServiceServer(server, &statsService{db: db})

	addr := fmt.Sprintf(":%d", config.AppConfig.ServicePort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听端口失败: %v", err)
	}

	log.Printf("Stats服务启动于 %s", addr)
	if err := server.Serve(listener); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
