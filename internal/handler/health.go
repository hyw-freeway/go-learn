// Package handler 是 HTTP 处理层，类似 Express 里的 controller。
//
// 职责（必须严格守住）：
//  1. 解析请求参数（Query/Body/Header）
//  2. 参数校验
//  3. 调用 service 层执行业务
//  4. 包装响应返回
//
// 不要做的事：
//   - 不写业务逻辑（交给 service）
//   - 不直接读 DB / Redis（交给 repository）
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Health 是健康检查 handler。
// 用途：让 K8s/网关/监控系统知道服务是否存活，是后端服务的"标配接口"。
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// Ping 一个最简单的 demo 接口，用来验证项目能跑起来。
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
		"from":    "ai-learn-backend",
	})
}

// Echo 接收 ?msg=xxx 参数，原样返回。
// 如果 msg 为空，返回 400 错误。
func Echo(c *gin.Context) {
	msg := c.Query("msg")
	if msg == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "msg is required",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"echo": msg,
	})
}

func Boom(c *gin.Context) {
	panic("boom! 这是一个故意触发的 panic")
}
