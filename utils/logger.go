package utils

import (
	"fmt"
	"time"
)

// LogLevel 日志级别对应的emoji
var logEmojis = map[string]string{
	"info":    "📄",
	"success": "✅",
	"warn":    "⚠️",
	"error":   "❌",
	"debug":   "🐛",
	"server":  "🚀",
	"network": "🌐",
	"auth":    "🔐",
	"proxy":   "🔄",
	"stream":  "📡",
}

// Logger 日志器
type Logger struct {
	source string
}

// NewLogger 创建日志器
func NewLogger(source string) *Logger {
	return &Logger{source: source}
}

// formatMessage 格式化日志消息
func (l *Logger) formatMessage(level, message string) string {
	emoji := logEmojis[level]
	if emoji == "" {
		emoji = "📄"
	}
	timestamp := time.Now().Format("2006/01/02 15:04:05")
	return fmt.Sprintf("%s[%s][%-15s]: %s", emoji, timestamp, l.source, message)
}

// Info 输出信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("info", fmt.Sprintf(format, args...)))
}

// Success 输出成功日志
func (l *Logger) Success(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("success", fmt.Sprintf(format, args...)))
}

// Warn 输出警告日志
func (l *Logger) Warn(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("warn", fmt.Sprintf(format, args...)))
}

// Error 输出错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("error", fmt.Sprintf(format, args...)))
}

// Debug 输出调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("debug", fmt.Sprintf(format, args...)))
}

// Server 输出服务器日志
func (l *Logger) Server(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("server", fmt.Sprintf(format, args...)))
}

// Network 输出网络日志
func (l *Logger) Network(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("network", fmt.Sprintf(format, args...)))
}

// Auth 输出认证日志
func (l *Logger) Auth(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("auth", fmt.Sprintf(format, args...)))
}

// Proxy 输出代理日志
func (l *Logger) Proxy(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("proxy", fmt.Sprintf(format, args...)))
}

// Stream 输出流日志
func (l *Logger) Stream(format string, args ...interface{}) {
	fmt.Println(l.formatMessage("stream", fmt.Sprintf(format, args...)))
}
