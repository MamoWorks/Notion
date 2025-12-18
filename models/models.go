package models

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

// CookieData 外部传入的Cookie数据
type CookieData struct {
	Cookie  string
	UserID  string
	SpaceID string
}

// ChatRequest OpenAI格式的聊天请求
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Stream      bool      `json:"stream"`
	NotionModel string    `json:"notion_model,omitempty"`
}

// Message 消息结构
type Message struct {
	Role      string      `json:"role"`
	Content   interface{} `json:"content"`
	CreatedAt string      `json:"createdAt,omitempty"`
}

// MessageContentPart 消息内容部分（用于数组格式）
type MessageContentPart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// NotionTranscriptConfigValue Notion转录配置
type NotionTranscriptConfigValue struct {
	Type  string `json:"type"`
	Model string `json:"model"`
}

// NotionTranscriptContextValue Notion上下文值
type NotionTranscriptContextValue struct {
	UserID          string `json:"userId"`
	SpaceID         string `json:"spaceId"`
	Surface         string `json:"surface"`
	Timezone        string `json:"timezone"`
	UserName        string `json:"userName"`
	SpaceName       string `json:"spaceName"`
	SpaceViewID     string `json:"spaceViewId"`
	CurrentDatetime string `json:"currentDatetime"`
}

// NotionTranscriptItem Notion转录项
type NotionTranscriptItem struct {
	ID    string      `json:"id"`
	Type  string      `json:"type"`
	Value interface{} `json:"value,omitempty"`
}

// NotionTranscriptItemByUser 用户消息转录项
type NotionTranscriptItemByUser struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Value     interface{} `json:"value,omitempty"`
	UserID    string      `json:"userId"`
	CreatedAt string      `json:"createdAt"`
}

// NotionDebugOverrides 调试重写设置
type NotionDebugOverrides struct {
	CachedInferences     map[string]interface{} `json:"cachedInferences"`
	AnnotationInferences map[string]interface{} `json:"annotationInferences"`
	EmitInferences       bool                   `json:"emitInferences"`
}

// NotionRequestBody Notion请求体
type NotionRequestBody struct {
	TraceID                 string                 `json:"traceId"`
	SpaceID                 string                 `json:"spaceId"`
	Transcript              []interface{}          `json:"transcript"`
	CreateThread            bool                   `json:"createThread"`
	DebugOverrides          NotionDebugOverrides   `json:"debugOverrides"`
	GenerateTitle           bool                   `json:"generateTitle"`
	SaveAllThreadOperations bool                   `json:"saveAllThreadOperations"`
}

// ChatCompletionChunk OpenAI流式响应块
type ChatCompletionChunk struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
}

// Choice 选择项
type Choice struct {
	Index        int          `json:"index"`
	Delta        ChoiceDelta  `json:"delta"`
	FinishReason *string      `json:"finish_reason"`
}

// ChoiceDelta 增量内容
type ChoiceDelta struct {
	Content *string `json:"content,omitempty"`
}

// ChatCompletionResponse 非流式响应
type ChatCompletionResponse struct {
	ID      string              `json:"id"`
	Object  string              `json:"object"`
	Created int64               `json:"created"`
	Model   string              `json:"model"`
	Choices []CompletionChoice  `json:"choices"`
	Usage   Usage               `json:"usage"`
}

// CompletionChoice 完成选择项
type CompletionChoice struct {
	Index        int              `json:"index"`
	Message      CompletionMessage `json:"message"`
	FinishReason string           `json:"finish_reason"`
}

// CompletionMessage 完成消息
type CompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Usage 使用量
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail 错误详情
type ErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

// NotionStreamData Notion流数据
type NotionStreamData struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// GenerateCustomID 生成自定义ID
func GenerateCustomID() string {
	prefix1 := "2036702a"
	prefix2 := "4d19"
	prefix5 := "00aa"

	randomHex := func(length int) string {
		const hexChars = "0123456789abcdef"
		result := make([]byte, length)
		for i := range result {
			result[i] = hexChars[rand.Intn(16)]
		}
		return string(result)
	}

	part3 := "80" + randomHex(2)
	part4 := randomHex(4)
	part5 := prefix5 + randomHex(8)

	return fmt.Sprintf("%s-%s-%s-%s-%s", prefix1, prefix2, part3, part4, part5)
}

// NewChatCompletionChunk 创建新的聊天完成块
func NewChatCompletionChunk(content *string, finishReason *string) *ChatCompletionChunk {
	return &ChatCompletionChunk{
		ID:      "chatcmpl-" + uuid.New().String(),
		Object:  "chat.completion.chunk",
		Created: time.Now().Unix(),
		Model:   "notion-proxy",
		Choices: []Choice{
			{
				Index: 0,
				Delta: ChoiceDelta{
					Content: content,
				},
				FinishReason: finishReason,
			},
		},
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
