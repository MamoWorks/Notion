package handlers

import (
	"net/http"
	"time"

	"notion-proxy/models"
	"notion-proxy/services"
	"notion-proxy/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var chatLogger = utils.NewLogger("ChatController")

// ChatHandler 聊天处理器
type ChatHandler struct {
	notionService *services.NotionService
}

// NewChatHandler 创建聊天处理器
func NewChatHandler(notionService *services.NotionService) *ChatHandler {
	return &ChatHandler{
		notionService: notionService,
	}
}

// HandleChatCompletions 处理聊天完成请求
func (h *ChatHandler) HandleChatCompletions(c *gin.Context) {
	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "Invalid request body: " + err.Error(),
				Type:    "invalid_request_error",
			},
		})
		return
	}

	// 验证请求
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "Invalid request: 'messages' field must be a non-empty array.",
				Type:    "invalid_request_error",
			},
		})
		return
	}

	// 获取cookie数据
	cookieDataInterface, exists := c.Get("cookieData")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "Cookie data not found",
				Type:    "authentication_error",
			},
		})
		return
	}
	cookieData := cookieDataInterface.(*models.CookieData)

	// 设置模型
	if req.Model != "" {
		req.NotionModel = req.Model
	}

	// 构建Notion请求
	notionReq, err := h.notionService.BuildNotionRequest(&req, cookieData)
	if err != nil {
		chatLogger.Error("构建Notion请求失败: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "Failed to build Notion request: " + err.Error(),
				Type:    "server_error",
			},
		})
		return
	}

	// 处理流式或非流式响应
	if req.Stream {
		h.handleStreamingResponse(c, notionReq, cookieData)
	} else {
		h.handleNonStreamingResponse(c, notionReq, cookieData, req.Model)
	}
}

// handleStreamingResponse 处理流式响应
func (h *ChatHandler) handleStreamingResponse(c *gin.Context, notionReq *models.NotionRequestBody, cookieData *models.CookieData) {
	// 设置SSE头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	// 获取writer和flusher
	writer := c.Writer
	flusher := func() {
		writer.Flush()
	}

	// 写入初始数据
	writer.Write([]byte(":\n\n"))
	flusher()

	// 发送流式请求
	err := h.notionService.SendStreamingRequest(notionReq, cookieData, writer, flusher)
	if err != nil {
		h.handleNotionError(c, err)
		return
	}
}

// handleNonStreamingResponse 处理非流式响应
func (h *ChatHandler) handleNonStreamingResponse(c *gin.Context, notionReq *models.NotionRequestBody, cookieData *models.CookieData, model string) {

	content, err := h.notionService.SendNonStreamingRequest(notionReq, cookieData)
	if err != nil {
		h.handleNotionError(c, err)
		return
	}

	// 构建响应
	if model == "" {
		model = "notion-proxy"
	}

	response := models.ChatCompletionResponse{
		ID:      "chatcmpl-" + uuid.New().String(),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   model,
		Choices: []models.CompletionChoice{
			{
				Index: 0,
				Message: models.CompletionMessage{
					Role:    "assistant",
					Content: content,
				},
				FinishReason: "stop",
			},
		},
		Usage: models.Usage{
			PromptTokens:     0,
			CompletionTokens: 0,
			TotalTokens:      0,
		},
	}

	c.JSON(http.StatusOK, response)
}

// handleNotionError 处理Notion错误
func (h *ChatHandler) handleNotionError(c *gin.Context, err error) {
	chatLogger.Error("Notion连接验证失败: %v", err)

	// 检查是否已发送响应头
	if c.Writer.Written() {
		return
	}

	httpErr, ok := err.(*services.HTTPError)
	if ok {
		switch httpErr.StatusCode {
		case 401:
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Cookie已失效或无效，请检查认证信息",
					Type:    "authentication_error",
				},
			})
		case 429:
			c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "请求过于频繁，请稍后重试",
					Type:    "rate_limit_error",
				},
			})
		default:
			c.JSON(http.StatusBadGateway, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Notion API不可用: " + httpErr.Message,
					Type:    "upstream_error",
				},
			})
		}
		return
	}

	c.JSON(http.StatusInternalServerError, models.ErrorResponse{
		Error: models.ErrorDetail{
			Message: "Internal server error: " + err.Error(),
			Type:    "server_error",
		},
	})
}
