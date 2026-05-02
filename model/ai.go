package model

// AIGenerateRequest AI生成文章请求
type AIGenerateRequest struct {
	Topic    string   `json:"topic" binding:"required"`
	Keywords []string `json:"keywords"`
	Tone     string   `json:"tone"`
	Length   string   `json:"length"`
}

// AIChatRequest AI对话请求
type AIChatRequest struct {
	Messages []ChatMessage `json:"messages" binding:"required"`
}

// ChatMessage 对话消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Type    string `json:"type,omitempty"`
}

// AIContinueRequest 续写请求
type AIContinueRequest struct {
	Content string `json:"content" binding:"required"`
	Context string `json:"context"`
}

// AIRewriteRequest 改写请求
type AIRewriteRequest struct {
	Content string `json:"content" binding:"required"`
	Style   string `json:"style"`
}

// AITitleRequest 生成标题请求
type AITitleRequest struct {
	Content string `json:"content" binding:"required"`
	Count   int    `json:"count"`
}

// AISummaryRequest 生成摘要请求
type AISummaryRequest struct {
	Content   string `json:"content" binding:"required"`
	MaxLength int    `json:"max_length"`
}

// AIOutlineRequest 生成大纲请求
type AIOutlineRequest struct {
	Topic    string `json:"topic" binding:"required"`
	Sections int    `json:"sections"`
}

// AIPolishRequest 润色请求
type AIPolishRequest struct {
	Content string `json:"content" binding:"required"`
}

// AITranslateRequest 翻译请求
type AITranslateRequest struct {
	Content    string `json:"content" binding:"required"`
	TargetLang string `json:"target_lang" binding:"required"`
}

// AIExpandRequest 扩写请求
type AIExpandRequest struct {
	Content      string `json:"content" binding:"required"`
	TargetLength int    `json:"target_length"`
}

// AISimplifyRequest 简化请求
type AISimplifyRequest struct {
	Content string `json:"content" binding:"required"`
}

// AIResponse AI响应
type AIResponse struct {
	Content string   `json:"content,omitempty"`
	Titles  []string `json:"titles,omitempty"`
	Summary string   `json:"summary,omitempty"`
	Outline string   `json:"outline,omitempty"`
}
