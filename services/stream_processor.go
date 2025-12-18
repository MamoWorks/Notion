package services

import (
	"bufio"
	"encoding/json"
	"io"

	"notion-proxy/models"
	"notion-proxy/utils"
)

var streamLogger = utils.NewLogger("StreamProcessor")

// StreamProcessor Notion流处理器
type StreamProcessor struct{}

// NewStreamProcessor 创建流处理器
func NewStreamProcessor() *StreamProcessor {
	return &StreamProcessor{}
}

// ProcessResponseStream 处理响应流数据
func (sp *StreamProcessor) ProcessResponseStream(body io.ReadCloser, writer io.Writer, flusher func()) error {
	defer body.Close()

	scanner := bufio.NewScanner(body)
	// 设置更大的缓冲区
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	responseReceived := false

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if !responseReceived {
			responseReceived = true
		}

		var data models.NotionStreamData
		if err := json.Unmarshal([]byte(line), &data); err != nil {
			streamLogger.Error("解析JSON出错: %v", err)
			continue
		}

		if data.Type == "markdown-chat" && data.Value != "" {
			chunk := models.NewChatCompletionChunk(&data.Value, nil)
			chunkJSON, err := json.Marshal(chunk)
			if err != nil {
				streamLogger.Error("序列化chunk出错: %v", err)
				continue
			}

			if _, err := writer.Write([]byte("data: " + string(chunkJSON) + "\n\n")); err != nil {
				return err
			}
			if flusher != nil {
				flusher()
			}
		}
	}

	if err := scanner.Err(); err != nil {
		streamLogger.Error("读取流出错: %v", err)
		return err
	}

	// 处理流结束
	sp.handleStreamEnd(responseReceived, writer, flusher)
	return nil
}

// handleStreamEnd 处理流结束
func (sp *StreamProcessor) handleStreamEnd(responseReceived bool, writer io.Writer, flusher func()) {
	if !responseReceived {
		streamLogger.Warn("未从Notion收到内容响应,请更换ip重试")
		noContentMsg := "未从Notion收到内容响应,请更换ip重试。"
		noContentReason := "no_content"
		noContentChunk := models.NewChatCompletionChunk(&noContentMsg, &noContentReason)
		if chunkJSON, err := json.Marshal(noContentChunk); err == nil {
			writer.Write([]byte("data: " + string(chunkJSON) + "\n\n"))
		}
	}

	// 发送结束块
	stopReason := "stop"
	endChunk := models.NewChatCompletionChunk(nil, &stopReason)
	if chunkJSON, err := json.Marshal(endChunk); err == nil {
		writer.Write([]byte("data: " + string(chunkJSON) + "\n\n"))
	}

	writer.Write([]byte("data: [DONE]\n\n"))
	if flusher != nil {
		flusher()
	}
}

// CollectFullResponse 收集完整响应（非流式）
func (sp *StreamProcessor) CollectFullResponse(body io.ReadCloser) (string, error) {
	defer body.Close()

	scanner := bufio.NewScanner(body)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	var fullContent string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var data models.NotionStreamData
		if err := json.Unmarshal([]byte(line), &data); err != nil {
			continue
		}

		if data.Type == "markdown-chat" && data.Value != "" {
			fullContent += data.Value
		}
	}

	if err := scanner.Err(); err != nil {
		return fullContent, err
	}

	return fullContent, nil
}
