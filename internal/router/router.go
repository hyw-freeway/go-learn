// Package router 集中注册所有路由。
//
// 单独抽出 router 包的好处：
//  1. 路由总览一目了然，所有 URL 都在这里
//  2. 方便写集成测试（直接构造 router 来发请求）
//  3. handler 可以按业务模块拆分而不污染入口
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-learn/backend/internal/handler"
	"github.com/ai-learn/backend/internal/middleware"
)

// New 构造一个完整的 Gin 引擎实例并注册所有路由。
func New() *gin.Engine {
	r := gin.New()

	// 全局中间件
	r.Use(gin.Recovery())         // panic 自动恢复，避免一个 panic 让整个进程挂掉
	r.Use(middleware.AccessLog()) // 访问日志

	// 健康检查（一般给 K8s/LB 用，不放在 /api 下）
	r.GET("/healthz", handler.Health)

	// 业务接口统一前缀 /api/v1
	api := r.Group("/api/v1")
	{
		api.GET("/ping", handler.Ping)
		api.GET("/echo", handler.Echo)
		api.GET("/boom", handler.Boom)
	}

	return r
}
