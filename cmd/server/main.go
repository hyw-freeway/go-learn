// Package main 是 ai-learn-backend 的服务入口。
//
// main 包的唯一职责是"组装"：
//  1. 读配置
//  2. 初始化依赖（DB / Redis / 日志，后续课程加入）
//  3. 构造 router
//  4. 启动 HTTP server，并实现优雅关闭
//
// 不在这里写任何业务逻辑。
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ai-learn/backend/internal/config"
	"github.com/ai-learn/backend/internal/router"
)

func main() {
	// 1. 加载配置
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}
	log.Printf("配置加载成功: app=%s env=%s port=%d", cfg.App.Name, cfg.App.Env, cfg.App.Port)

	// 2. 构造 router
	r := router.New()

	// 3. 配置 HTTP server（标准库的 http.Server 可控性比 r.Run 更高）
	srv := &http.Server{
		Addr:           fmt.Sprintf(":%d", cfg.App.Port),
		Handler:        r,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	// 4. 在 goroutine 里启动，主 goroutine 监听信号实现优雅关闭
	go func() {
		log.Printf("HTTP 服务监听 http://localhost%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务启动失败: %v", err)
		}
	}()

	// 5. 优雅关闭：收到 Ctrl+C 或 kill 信号后，给已有请求 10s 处理完
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("收到关闭信号，开始优雅关闭...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("服务关闭异常: %v", err)
	}
	log.Println("服务已优雅关闭")
}
