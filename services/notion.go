package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"notion-proxy/config"
	"notion-proxy/models"
	"notion-proxy/utils"

	http "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

const notionAPIURL = "https://www.notion.so/api/v3/runInferenceTranscript"

var notionLogger = utils.NewLogger("NotionService")

// NotionService Notion服务
type NotionService struct {
	requestBuilder  *RequestBuilder
	streamProcessor *StreamProcessor
	config          *config.Config
}

// NewNotionService 创建Notion服务
func NewNotionService(cfg *config.Config) (*NotionService, error) {
	return &NotionService{
		requestBuilder:  NewRequestBuilder(),
		streamProcessor: NewStreamProcessor(),
		config:          cfg,
	}, nil
}

// createClient 每次请求创建新的客户端（更真实的浏览器行为）
func (ns *NotionService) createClient() (tls_client.HttpClient, error) {
	jar := tls_client.NewCookieJar()

	options := []tls_client.HttpClientOption{
		tls_client.WithTimeoutSeconds(300),
		tls_client.WithClientProfile(profiles.Chrome_124),
		tls_client.WithRandomTLSExtensionOrder(),
		tls_client.WithCookieJar(jar),
		tls_client.WithNotFollowRedirects(),
		tls_client.WithInsecureSkipVerify(),
	}

	if ns.config.ProxyURL != "" {
		options = append(options, tls_client.WithProxyUrl(ns.config.ProxyURL))
		notionLogger.Proxy("使用固定代理: %s", ns.config.ProxyURL)
	}

	return tls_client.NewHttpClient(tls_client.NewNoopLogger(), options...)
}

// BuildNotionRequest 构建Notion请求体
func (ns *NotionService) BuildNotionRequest(req *models.ChatRequest, cookieData *models.CookieData) (*models.NotionRequestBody, error) {
	return ns.requestBuilder.BuildNotionRequest(req, cookieData)
}

// buildHeaders 构建HTTP请求头
func (ns *NotionService) buildHeaders(cookieData *models.CookieData) http.Header {
	headers := http.Header{
		"Content-Type":                {"application/json"},
		"Accept":                      {"application/x-ndjson"},
		"Accept-Language":             {"en-US,en;q=0.9"},
		"notion-audit-log-platform":   {"web"},
		"notion-client-version":       {"23.13.0.3686"},
		"Origin":                      {"https://www.notion.so"},
		"Referer":                     {"https://www.notion.so/chat"},
		"User-Agent":                  {"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36"},
		"x-notion-active-user-header": {cookieData.UserID},
		"x-notion-space-id":           {cookieData.SpaceID},
		"Cookie":                      {cookieData.Cookie},
	}

	// 设置Header顺序
	headers[http.HeaderOrderKey] = []string{
		"content-type",
		"accept",
		"accept-language",
		"notion-audit-log-platform",
		"notion-client-version",
		"origin",
		"referer",
		"user-agent",
		"x-notion-active-user-header",
		"x-notion-space-id",
		"cookie",
	}

	return headers
}

// SendStreamingRequest 发送流式请求
func (ns *NotionService) SendStreamingRequest(notionReq *models.NotionRequestBody, cookieData *models.CookieData, writer io.Writer, flusher func()) error {

	body, err := json.Marshal(notionReq)
	if err != nil {
		return fmt.Errorf("序列化请求体失败: %w", err)
	}

	client, err := ns.createClient()
	if err != nil {
		return fmt.Errorf("创建TLS客户端失败: %w", err)
	}

	req, err := http.NewRequest("POST", notionAPIURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header = ns.buildHeaders(cookieData)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}

	if resp.StatusCode == 401 {
		resp.Body.Close()
		return &HTTPError{StatusCode: 401, Message: "外部传入的cookie已失效"}
	}

	if resp.StatusCode != 200 {
		resp.Body.Close()
		return &HTTPError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("HTTP error! status: %d", resp.StatusCode)}
	}

	return ns.streamProcessor.ProcessResponseStream(resp.Body, writer, flusher)
}

// SendNonStreamingRequest 发送非流式请求
func (ns *NotionService) SendNonStreamingRequest(notionReq *models.NotionRequestBody, cookieData *models.CookieData) (string, error) {

	body, err := json.Marshal(notionReq)
	if err != nil {
		return "", fmt.Errorf("序列化请求体失败: %w", err)
	}

	client, err := ns.createClient()
	if err != nil {
		return "", fmt.Errorf("创建TLS客户端失败: %w", err)
	}

	req, err := http.NewRequest("POST", notionAPIURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header = ns.buildHeaders(cookieData)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}

	if resp.StatusCode == 401 {
		resp.Body.Close()
		return "", &HTTPError{StatusCode: 401, Message: "外部传入的cookie已失效"}
	}

	if resp.StatusCode != 200 {
		resp.Body.Close()
		return "", &HTTPError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("HTTP error! status: %d", resp.StatusCode)}
	}

	return ns.streamProcessor.CollectFullResponse(resp.Body)
}

// HTTPError HTTP错误
type HTTPError struct {
	StatusCode int
	Message    string
}

func (e *HTTPError) Error() string {
	return e.Message
}
