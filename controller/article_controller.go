package controller

import (
	"ai-blog/model"
	"ai-blog/service"
	"ai-blog/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ArticleController struct {
	articleService *service.ArticleService
}

func NewArticleController(articleService *service.ArticleService) *ArticleController {
	return &ArticleController{articleService: articleService}
}

func (c *ArticleController) Create(ctx *gin.Context) {
	var req model.CreateArticleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	userID, _ := ctx.Get("userID")
	article, err := c.articleService.CreateArticle(userID.(uint), &req)
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.Success(ctx, article)
}

func (c *ArticleController) GetByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid article id")
		return
	}

	article, err := c.articleService.GetArticle(uint(id))
	if err != nil {
		utils.NotFound(ctx, err.Error())
		return
	}

	utils.Success(ctx, article)
}

func (c *ArticleController) GetList(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	status := ctx.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	articles, total, err := c.articleService.GetArticles(page, pageSize, status)
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.Success(ctx, gin.H{
		"list":      articles,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (c *ArticleController) GetMyArticles(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	userID, _ := ctx.Get("userID")
	articles, total, err := c.articleService.GetUserArticles(userID.(uint), page, pageSize)
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.Success(ctx, gin.H{
		"list":      articles,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (c *ArticleController) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid article id")
		return
	}

	var req model.UpdateArticleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	userID, _ := ctx.Get("userID")
	article, err := c.articleService.UpdateArticle(uint(id), userID.(uint), &req)
	if err != nil {
		if err.Error() == "unauthorized" {
			utils.Error(ctx, 403, err.Error())
			return
		}
		utils.NotFound(ctx, err.Error())
		return
	}

	utils.Success(ctx, article)
}

func (c *ArticleController) Delete(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid article id")
		return
	}

	userID, _ := ctx.Get("userID")
	if err := c.articleService.DeleteArticle(uint(id), userID.(uint)); err != nil {
		if err.Error() == "unauthorized" {
			utils.Error(ctx, 403, err.Error())
			return
		}
		utils.NotFound(ctx, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"message": "article deleted successfully"})
}
