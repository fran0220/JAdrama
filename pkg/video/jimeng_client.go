package video

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// JimengClient 通过 jimeng-api 服务同步生成视频
// jimeng-api 内部处理轮询（SmartPoller，最长 15 分钟），Go 侧无需 goroutine 轮询
type JimengClient struct {
	BaseURL    string // jimeng-api 地址，e.g. "https://jimeng-api-production-bfe1.up.railway.app"
	SessionID  string // 即梦 session_id，通过 Bearer token 传递
	Model      string // e.g. "jimeng-video-4.0"
	HTTPClient *http.Client
}

// jimeng-api 请求结构
type jimengVideoRequest struct {
	Model     string   `json:"model"`
	Prompt    string   `json:"prompt"`
	Ratio     string   `json:"ratio,omitempty"`
	Duration  int      `json:"duration,omitempty"`
	FilePaths []string `json:"file_paths,omitempty"` // 参考图片 URL 列表
}

// jimeng-api 响应结构
type jimengVideoResponse struct {
	Data []struct {
		URL string `json:"url"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error,omitempty"`
}

func NewJimengClient(baseURL, sessionID, model string) *JimengClient {
	if model == "" {
		model = "jimeng-video-4.0"
	}
	// 去掉尾部斜杠
	baseURL = strings.TrimRight(baseURL, "/")

	return &JimengClient{
		BaseURL:   baseURL,
		SessionID: sessionID,
		Model:     model,
		HTTPClient: &http.Client{
			// jimeng-api 内部最长轮询 15 分钟 + 余量
			Timeout: 20 * time.Minute,
		},
	}
}

func (c *JimengClient) GenerateVideo(imageURL, prompt string, opts ...VideoOption) (*VideoResult, error) {
	options := &VideoOptions{
		Duration:    5,
		AspectRatio: "16:9",
	}
	for _, opt := range opts {
		opt(options)
	}

	model := c.Model
	if options.Model != "" {
		model = options.Model
	}

	// 构建参考图片列表
	var filePaths []string
	if imageURL != "" {
		filePaths = append(filePaths, imageURL)
	}
	// 首帧也作为参考图
	if options.FirstFrameURL != "" {
		// 如果 imageURL 为空，首帧作为主参考图
		if imageURL == "" {
			filePaths = append(filePaths, options.FirstFrameURL)
		}
	}
	// 多图参考模式
	if len(options.ReferenceImageURLs) > 0 {
		filePaths = append(filePaths, options.ReferenceImageURLs...)
	}

	ratio := options.AspectRatio
	if ratio == "" {
		ratio = "16:9"
	}

	duration := options.Duration
	if duration <= 0 {
		duration = 5
	}

	reqBody := jimengVideoRequest{
		Model:     model,
		Prompt:    prompt,
		Ratio:     ratio,
		Duration:  duration,
		FilePaths: filePaths,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := c.BaseURL + "/v1/videos/generations"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.SessionID)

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

	var result jimengVideoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if result.Error != nil {
		return nil, fmt.Errorf("jimeng-api error: %s", result.Error.Message)
	}

	if len(result.Data) == 0 || result.Data[0].URL == "" {
		return nil, fmt.Errorf("no video URL in response")
	}

	return &VideoResult{
		Status:    "completed",
		VideoURL:  result.Data[0].URL,
		Completed: true,
		Duration:  duration,
	}, nil
}

// GetTaskStatus jimeng-api 内部完成轮询后同步返回，此方法通常不需要
func (c *JimengClient) GetTaskStatus(taskID string) (*VideoResult, error) {
	return nil, fmt.Errorf("not supported: jimeng-api returns results synchronously")
}
