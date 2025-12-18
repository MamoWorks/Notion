package services

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"notion-proxy/models"
	"notion-proxy/utils"

	"github.com/google/uuid"
)

var builderLogger = utils.NewLogger("RequestBuilder")

// RequestBuilder Notion请求构建器
type RequestBuilder struct{}

// NewRequestBuilder 创建请求构建器
func NewRequestBuilder() *RequestBuilder {
	return &RequestBuilder{}
}

// BuildNotionRequest 构建Notion请求体
func (rb *RequestBuilder) BuildNotionRequest(req *models.ChatRequest, cookieData *models.CookieData) (*models.NotionRequestBody, error) {
	if cookieData == nil {
		return nil, fmt.Errorf("没有可用的cookie数据")
	}

	now := time.Now()
	isoString := now.Format(time.RFC3339)

	userName, spaceName := rb.generateRandomNames()
	transcript := rb.buildTranscript(req, cookieData, isoString, userName, spaceName)

	return &models.NotionRequestBody{
		TraceID:      uuid.New().String(),
		SpaceID:      cookieData.SpaceID,
		Transcript:   transcript,
		CreateThread: true,
		DebugOverrides: models.NotionDebugOverrides{
			CachedInferences:     make(map[string]interface{}),
			AnnotationInferences: make(map[string]interface{}),
			EmitInferences:       false,
		},
		GenerateTitle:           false,
		SaveAllThreadOperations: false,
	}, nil
}

// generateRandomNames 生成随机用户名和空间名
func (rb *RequestBuilder) generateRandomNames() (string, string) {
	randomWords := []string{
		"Project", "Workspace", "Team", "Studio",
		"Lab", "Hub", "Zone", "Space",
	}

	userName := fmt.Sprintf("User%d", rand.Intn(900)+100)
	spaceName := fmt.Sprintf("%s %d", randomWords[rand.Intn(len(randomWords))], rand.Intn(99)+1)

	return userName, spaceName
}

// buildTranscript 构建transcript数组
func (rb *RequestBuilder) buildTranscript(req *models.ChatRequest, cookieData *models.CookieData, isoString, userName, spaceName string) []interface{} {
	var transcript []interface{}

	// 确定使用的模型
	modelToUse := req.NotionModel
	if modelToUse == "" {
		modelToUse = req.Model
	}

	// 添加配置项
	transcript = append(transcript, models.NotionTranscriptItem{
		ID:   models.GenerateCustomID(),
		Type: "config",
		Value: models.NotionTranscriptConfigValue{
			Type:  "markdown-chat",
			Model: modelToUse,
		},
	})

	// 添加上下文
	transcript = append(transcript, models.NotionTranscriptItem{
		ID:   models.GenerateCustomID(),
		Type: "context",
		Value: models.NotionTranscriptContextValue{
			UserID:          cookieData.UserID,
			SpaceID:         cookieData.SpaceID,
			Surface:         "home_module",
			Timezone:        "America/Los_Angeles",
			UserName:        userName,
			SpaceName:       spaceName,
			SpaceViewID:     uuid.New().String(),
			CurrentDatetime: isoString,
		},
	})

	// 添加agent集成
	transcript = append(transcript, models.NotionTranscriptItem{
		ID:   models.GenerateCustomID(),
		Type: "agent-integration",
	})

	// 添加消息
	for _, msg := range req.Messages {
		content := rb.processMessageContent(msg.Content)
		createdAt := msg.CreatedAt
		if createdAt == "" {
			createdAt = isoString
		}

		itemType := "user"
		var value interface{}

		if msg.Role == "assistant" {
			itemType = "markdown-chat"
			value = content
		} else if msg.Role == "system" {
			value = [][]string{{fmt.Sprintf("<system>\n\n%s\n\n</system>", content)}}
		} else {
			value = [][]string{{content}}
		}

		transcript = append(transcript, models.NotionTranscriptItemByUser{
			ID:        models.GenerateCustomID(),
			Type:      itemType,
			Value:     value,
			UserID:    cookieData.UserID,
			CreatedAt: createdAt,
		})
	}

	return transcript
}

// processMessageContent 处理消息内容
func (rb *RequestBuilder) processMessageContent(content interface{}) string {
	switch v := content.(type) {
	case string:
		return v
	case []interface{}:
		var textContent string
		for _, part := range v {
			if partMap, ok := part.(map[string]interface{}); ok {
				if partMap["type"] == "text" {
					if text, ok := partMap["text"].(string); ok {
						textContent += "<UserMessage>\n\n" + text + "\n\n</UserMessage>\n\n"
					}
				}
			}
		}
		return textContent
	default:
		// 尝试JSON序列化后处理
		if data, err := json.Marshal(content); err == nil {
			var parts []models.MessageContentPart
			if json.Unmarshal(data, &parts) == nil {
				var textContent string
				for _, part := range parts {
					if part.Type == "text" {
						textContent += "<UserMessage>\n\n" + part.Text + "\n\n</UserMessage>\n\n"
					}
				}
				return textContent
			}
		}
		return ""
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
