package middleware

import (
	"time"

	"notion-proxy/utils"

	"github.com/gin-gonic/gin"
)

var middlewareLogger = utils.NewLogger("Middleware")

// RequestLogger 请求日志中间件
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 处理请求
		c.Next()

		// 记录请求完成时间
		duration := time.Since(start)
		middlewareLogger.Info("[%s] - %s %d %v", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), duration)
	}
}
