package service

import (
	"ai-blog/model"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type AIService struct {
	apiKey string
	apiURL string
	model  string
}

func NewAIService() *AIService {
	return &AIService{
		apiKey: os.Getenv("AI_API_KEY"),
		apiURL: os.Getenv("AI_API_URL"),
		model:  os.Getenv("AI_MODEL"),
	}
}

// IsConfigured 检查AI服务是否已配置
func (s *AIService) IsConfigured() bool {
	return s.apiKey != "" && s.apiURL != "" && s.model != ""
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type AIResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ChatMessage 用于前端对话
 type ChatMessage struct {
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
}

// generateContent 基础内容生成
func (s *AIService) generateContent(prompt string, systemPrompt string) (string, error) {
	if !s.IsConfigured() {
		return "", errors.New("AI服务未配置，请在.env文件中设置AI_API_KEY、AI_API_URL和AI_MODEL")
	}

	messages := []Message{}
	if systemPrompt != "" {
		messages = append(messages, Message{Role: "system", Content: systemPrompt})
	}
	messages = append(messages, Message{Role: "user", Content: prompt})

	reqBody := AIRequest{
		Model:       s.model,
		Messages:    messages,
		Temperature: 0.7,
		MaxTokens:   4000,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("请求序列化失败: %w", err)
	}

	req, err := http.NewRequest("POST", s.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求AI服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode == 429 {
		return "", errors.New("AI服务请求过于频繁，请稍后再试")
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI服务返回错误 (状态码: %d): %s", resp.StatusCode, string(body))
	}

	var aiResp AIResponse
	if err := json.Unmarshal(body, &aiResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if aiResp.Error != nil {
		return "", errors.New("AI服务错误: " + aiResp.Error.Message)
	}

	if len(aiResp.Choices) == 0 {
		return "", errors.New("AI未返回任何内容")
	}

	return strings.TrimSpace(aiResp.Choices[0].Message.Content), nil
}

// Chat 通用对话接口
func (s *AIService) Chat(messages []ChatMessage) (string, error) {
	systemPrompt := `你是一位专业的写作助手，擅长帮助用户创作各种类型的文章。
你的特点：
1. 能够根据用户需求生成高质量的文章内容
2. 支持续写、改写、润色等多种写作辅助功能
3. 理解Markdown格式，可以输出格式良好的文本
4. 回复简洁专业，直接输出内容，不需要过多解释

当用户要求生成文章时，请直接输出文章内容，使用Markdown格式。`

	// 构建对话历史
	var prompt strings.Builder
	for _, msg := range messages {
		if msg.Role == "user" {
			prompt.WriteString("用户: " + msg.Content + "\n")
		} else {
			prompt.WriteString("助手: " + msg.Content + "\n")
		}
	}
	prompt.WriteString("助手: ")

	return s.generateContent(prompt.String(), systemPrompt)
}

// GenerateArticle 生成文章
func (s *AIService) GenerateArticle(req model.AIGenerateRequest) (string, error) {
	systemPrompt := "你是一位专业的博客作者，擅长创作高质量的技术文章。请直接输出文章内容，使用Markdown格式，不需要额外的说明。"

	keywordsStr := ""
	if len(req.Keywords) > 0 {
		keywordsStr = fmt.Sprintf("，需要包含以下关键词: %s", strings.Join(req.Keywords, ", "))
	}

	prompt := fmt.Sprintf(`请创作一篇博客文章：
主题: %s%s
语气风格: %s
期望长度: %s

要求：
1. 使用Markdown格式
2. 包含合适的标题层级
3. 内容要有深度和见解
4. 结构清晰，逻辑连贯

请直接输出文章内容：`, req.Topic, keywordsStr, req.Tone, req.Length)

	return s.generateContent(prompt, systemPrompt)
}

// ContinueWriting 续写
func (s *AIService) ContinueWriting(content string, context string) (string, error) {
	systemPrompt := "你是一位专业的写作助手，擅长根据已有内容继续写作。请保持与原文相同的风格和语气。"

	prompt := fmt.Sprintf(`请根据以下内容继续写作：

已有内容：
%s

续写要求：%s

请直接输出续写的内容，保持与原文风格一致：`, content, context)

	return s.generateContent(prompt, systemPrompt)
}

// Rewrite 改写
func (s *AIService) Rewrite(content string, style string) (string, error) {
	systemPrompt := "你是一位专业的编辑，擅长改写和润色文章。"

	prompt := fmt.Sprintf(`请对以下内容进行改写：

原文：
%s

改写要求：%s

请直接输出改写后的内容：`, content, style)

	return s.generateContent(prompt, systemPrompt)
}

// GenerateTitle 生成标题
func (s *AIService) GenerateTitle(content string, count int) ([]string, error) {
	systemPrompt := "你是一位擅长起标题的专家。"

	prompt := fmt.Sprintf(`请为以下文章生成%d个吸引人的标题：

文章内容：
%s

要求：
1. 标题要简洁有力
2. 能够吸引读者点击
3. 准确反映文章主题

请以JSON数组格式返回，例如：["标题1", "标题2", "标题3"]`, count, content)

	result, err := s.generateContent(prompt, systemPrompt)
	if err != nil {
		return nil, err
	}

	var titles []string
	if err := json.Unmarshal([]byte(result), &titles); err != nil {
		// 如果JSON解析失败，尝试按行分割
		lines := strings.Split(result, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			line = strings.Trim(line, `"'[]`)
			if line != "" && !strings.HasPrefix(line, "```") {
				titles = append(titles, line)
			}
		}
		if len(titles) == 0 {
			titles = []string{result}
		}
	}

	return titles, nil
}

// GenerateSummary 生成摘要
func (s *AIService) GenerateSummary(content string, maxLength int) (string, error) {
	systemPrompt := "你是一位专业的摘要撰写专家。"

	prompt := fmt.Sprintf(`请为以下文章生成摘要，限制在%d字以内：

文章内容：
%s

要求：
1. 准确概括文章核心内容
2. 语言简洁精炼
3. 吸引读者继续阅读

请直接输出摘要内容：`, maxLength, content)

	return s.generateContent(prompt, systemPrompt)
}

// GenerateOutline 生成大纲
func (s *AIService) GenerateOutline(topic string, sections int) (string, error) {
	systemPrompt := "你是一位专业的文章结构规划师。"

	prompt := fmt.Sprintf(`请为以下主题生成文章大纲，包含%d个主要部分：

主题：%s

要求：
1. 使用Markdown格式
2. 层级清晰（使用# ## ###）
3. 每个部分有简要说明
4. 逻辑结构合理

请输出大纲：`, sections, topic)

	return s.generateContent(prompt, systemPrompt)
}

// Polish 润色
func (s *AIService) Polish(content string) (string, error) {
	systemPrompt := "你是一位资深的文字编辑，擅长润色和优化文章。"

	prompt := fmt.Sprintf(`请润色以下文章，使其更加流畅和专业：

原文：
%s

润色要求：
1. 优化语句表达，使其更流畅
2. 修正语法错误
3. 提升专业性和可读性
4. 保持原文的核心意思和结构

请直接输出润色后的内容：`, content)

	return s.generateContent(prompt, systemPrompt)
}

// Translate 翻译
func (s *AIService) Translate(content string, targetLang string) (string, error) {
	systemPrompt := "你是一位专业的翻译专家。"

	prompt := fmt.Sprintf(`请将以下内容翻译成%s：

原文：
%s

要求：
1. 保持原文的语气和风格
2. 翻译准确流畅
3. 专业术语翻译恰当

请直接输出翻译后的内容：`, targetLang, content)

	return s.generateContent(prompt, systemPrompt)
}

// Expand 扩写
func (s *AIService) Expand(content string, targetLength int) (string, error) {
	systemPrompt := "你是一位擅长扩写内容的写作专家。"

	prompt := fmt.Sprintf(`请将以下内容扩写到约%d字：

原文：
%s

要求：
1. 保持原文核心意思
2. 增加细节和例证
3. 丰富内容层次
4. 保持逻辑连贯

请直接输出扩写后的内容：`, targetLength, content)

	return s.generateContent(prompt, systemPrompt)
}

// Simplify 简化
func (s *AIService) Simplify(content string) (string, error) {
	systemPrompt := "你是一位擅长将复杂内容简化的专家。"

	prompt := fmt.Sprintf(`请将以下内容简化，使其更易理解：

原文：
%s

要求：
1. 使用通俗易懂的语言
2. 保留核心信息
3. 去除冗余内容
4. 适合普通读者阅读

请直接输出简化后的内容：`, content)

	return s.generateContent(prompt, systemPrompt)
}
