package image

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// GeminiProxyClient 通过 OpenAI 兼容格式调用 Gemini 代理生成图片
// 代理地址如 api.tu-zi.com/v1/images/generations，同步返回结果
type GeminiProxyClient struct {
	BaseURL    string // e.g. "https://api.tu-zi.com/v1"
	APIKey     string
	Model      string // e.g. "gemini-3-pro-image-preview-4k"
	HTTPClient *http.Client
}

// OpenAI 兼容的请求/响应结构
type openAIImageRequest struct {
	Model          string `json:"model"`
	Prompt         string `json:"prompt"`
	Size           string `json:"size,omitempty"`
	ResponseFormat string `json:"response_format"`
	N              int    `json:"n,omitempty"`
}

type openAIImageResponse struct {
	Data []struct {
		URL     string `json:"url,omitempty"`
		B64JSON string `json:"b64_json,omitempty"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func NewGeminiProxyClient(baseURL, apiKey, model string) *GeminiProxyClient {
	if baseURL == "" {
		baseURL = "https://api.tu-zi.com/v1"
	}
	if model == "" {
		model = "gemini-3-pro-image-preview-4k"
	}
	// 去掉尾部斜杠
	baseURL = strings.TrimRight(baseURL, "/")

	return &GeminiProxyClient{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Model:   model,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Minute,
		},
	}
}

func (c *GeminiProxyClient) GenerateImage(prompt string, opts ...ImageOption) (*ImageResult, error) {
	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("prompt is required for image generation")
	}

	options := &ImageOptions{
		Size:    "1:1",
		Quality: "standard",
	}
	for _, opt := range opts {
		opt(options)
	}

	model := c.Model
	if options.Model != "" {
		model = options.Model
	}

	// 构建完整的 prompt（包含负面提示词和参考图说明）
	fullPrompt := prompt
	if options.NegativePrompt != "" {
		fullPrompt += fmt.Sprintf("\n\nNegative prompt: %s", options.NegativePrompt)
	}

	// 确定 size 参数
	size := options.Size
	if size == "" {
		size = "1:1"
	}

	reqBody := openAIImageRequest{
		Model:          model,
		Prompt:         fullPrompt,
		Size:           size,
		ResponseFormat: "url",
		N:              1,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := c.BaseURL + "/images/generations"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		bodyStr := string(body)
		if len(bodyStr) > 1000 {
			bodyStr = fmt.Sprintf("%s ... %s", bodyStr[:500], bodyStr[len(bodyStr)-500:])
		}
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, bodyStr)
	}

	var result openAIImageResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if result.Error != nil {
		return nil, fmt.Errorf("API error: %s", result.Error.Message)
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no image generated in response")
	}

	imageURL := result.Data[0].URL
	if imageURL == "" {
		// 尝试使用 b64_json
		if result.Data[0].B64JSON != "" {
			imageURL = fmt.Sprintf("data:image/png;base64,%s", result.Data[0].B64JSON)
		} else {
			return nil, fmt.Errorf("no image URL or base64 data in response")
		}
	}

	return &ImageResult{
		Status:    "completed",
		ImageURL:  imageURL,
		Completed: true,
	}, nil
}

// GetTaskStatus Gemini 代理是同步的，不需要轮询
func (c *GeminiProxyClient) GetTaskStatus(taskID string) (*ImageResult, error) {
	return nil, fmt.Errorf("not supported: gemini proxy returns results synchronously")
}
