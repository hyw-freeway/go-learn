// Package middleware 存放所有 HTTP 中间件。
//
// 中间件 = Express 里的 app.use((req, res, next) => {...})。
// Gin 的中间件本质就是一个 gin.HandlerFunc，在 c.Next() 前后插入逻辑。
package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// AccessLog 打印每个请求的访问日志：方法 + 路径 + 状态码 + 耗时。
// 真实项目会换成结构化日志（zap/slog），这里先用标准库 log 演示。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next() // 放行后续 handler

		latency := time.Since(start)
		log.Printf("[ACCESS] %s %s -> %d (%s)",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			latency,
		)
	}
}
