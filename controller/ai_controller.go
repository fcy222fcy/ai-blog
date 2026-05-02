package controller

import (
	"ai-blog/model"
	"ai-blog/service"
	"ai-blog/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AIController struct {
	aiService *service.AIService
}

func NewAIController(aiService *service.AIService) *AIController {
	return &AIController{aiService: aiService}
}

// Chat AI对话
func (c *AIController) Chat(ctx *gin.Context) {
	var req model.AIChatRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	// 转换消息格式
	messages := make([]service.ChatMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = service.ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
			Type:    msg.Type,
		}
	}

	content, err := c.aiService.Chat(messages)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// GenerateArticle 生成文章
func (c *AIController) GenerateArticle(ctx *gin.Context) {
	var req model.AIGenerateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	// 设置默认值
	if req.Tone == "" {
		req.Tone = "专业"
	}
	if req.Length == "" {
		req.Length = "中等"
	}

	content, err := c.aiService.GenerateArticle(req)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// ContinueWriting 续写
func (c *AIController) ContinueWriting(ctx *gin.Context) {
	var req model.AIContinueRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	content, err := c.aiService.ContinueWriting(req.Content, req.Context)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// Rewrite 改写
func (c *AIController) Rewrite(ctx *gin.Context) {
	var req model.AIRewriteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	if req.Style == "" {
		req.Style = "更正式"
	}

	content, err := c.aiService.Rewrite(req.Content, req.Style)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// GenerateTitle 生成标题
func (c *AIController) GenerateTitle(ctx *gin.Context) {
	var req model.AITitleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	if req.Count <= 0 {
		req.Count = 5
	}

	titles, err := c.aiService.GenerateTitle(req.Content, req.Count)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"titles": titles})
}

// GenerateSummary 生成摘要
func (c *AIController) GenerateSummary(ctx *gin.Context) {
	var req model.AISummaryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	if req.MaxLength <= 0 {
		req.MaxLength = 200
	}

	summary, err := c.aiService.GenerateSummary(req.Content, req.MaxLength)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"summary": summary})
}

// GenerateOutline 生成大纲
func (c *AIController) GenerateOutline(ctx *gin.Context) {
	var req model.AIOutlineRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	if req.Sections <= 0 {
		req.Sections = 5
	}

	outline, err := c.aiService.GenerateOutline(req.Topic, req.Sections)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"outline": outline})
}

// Polish 润色
func (c *AIController) Polish(ctx *gin.Context) {
	var req model.AIPolishRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	content, err := c.aiService.Polish(req.Content)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// Translate 翻译
func (c *AIController) Translate(ctx *gin.Context) {
	var req model.AITranslateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	content, err := c.aiService.Translate(req.Content, req.TargetLang)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// Expand 扩写
func (c *AIController) Expand(ctx *gin.Context) {
	var req model.AIExpandRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	if req.TargetLength <= 0 {
		req.TargetLength = 1000
	}

	content, err := c.aiService.Expand(req.Content, req.TargetLength)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// Simplify 简化
func (c *AIController) Simplify(ctx *gin.Context) {
	var req model.AISimplifyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	content, err := c.aiService.Simplify(req.Content)
	if err != nil {
		utils.Error(ctx, http.StatusServiceUnavailable, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"content": content})
}

// CheckStatus 检查AI服务状态
func (c *AIController) CheckStatus(ctx *gin.Context) {
	isConfigured := c.aiService.IsConfigured()
	utils.Success(ctx, gin.H{
		"configured": isConfigured,
		"message":    "AI服务已配置",
	})
}
