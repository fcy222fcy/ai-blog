package controller

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ai-blog/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadController struct{}

func NewUploadController() *UploadController {
	return &UploadController{}
}

// UploadImage 上传图片
func (c *UploadController) UploadImage(ctx *gin.Context) {
	// 获取上传的文件
	file, err := ctx.FormFile("file")
	if err != nil {
		utils.BadRequest(ctx, "请选择要上传的文件")
		return
	}

	// 检查文件类型
	allowedTypes := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := false
	for _, t := range allowedTypes {
		if ext == t {
			allowed = true
			break
		}
	}
	if !allowed {
		utils.BadRequest(ctx, "只允许上传图片文件 (jpg, jpeg, png, gif, webp)")
		return
	}

	// 检查文件大小 (最大 5MB)
	if file.Size > 5*1024*1024 {
		utils.BadRequest(ctx, "文件大小不能超过 5MB")
		return
	}

	// 创建上传目录
	uploadDir := "uploads/images"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		utils.InternalServerError(ctx, "创建上传目录失败")
		return
	}

	// 生成唯一文件名
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filepath := filepath.Join(uploadDir, filename)

	// 保存文件
	if err := ctx.SaveUploadedFile(file, filepath); err != nil {
		utils.InternalServerError(ctx, "保存文件失败")
		return
	}

	// 返回文件URL
	fileURL := fmt.Sprintf("/uploads/images/%s", filename)
	utils.Success(ctx, gin.H{
		"url": fileURL,
		"name": file.Filename,
		"size": file.Size,
	})
}

// UploadAvatar 上传头像
func (c *UploadController) UploadAvatar(ctx *gin.Context) {
	// 获取上传的文件
	file, err := ctx.FormFile("file")
	if err != nil {
		utils.BadRequest(ctx, "请选择要上传的文件")
		return
	}

	// 检查文件类型
	allowedTypes := []string{".jpg", ".jpeg", ".png"}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := false
	for _, t := range allowedTypes {
		if ext == t {
			allowed = true
			break
		}
	}
	if !allowed {
		utils.BadRequest(ctx, "只允许上传图片文件 (jpg, jpeg, png)")
		return
	}

	// 检查文件大小 (最大 2MB)
	if file.Size > 2*1024*1024 {
		utils.BadRequest(ctx, "文件大小不能超过 2MB")
		return
	}

	// 创建上传目录
	uploadDir := "uploads/avatars"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		utils.InternalServerError(ctx, "创建上传目录失败")
		return
	}

	// 生成唯一文件名
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filepath := filepath.Join(uploadDir, filename)

	// 保存文件
	if err := ctx.SaveUploadedFile(file, filepath); err != nil {
		utils.InternalServerError(ctx, "保存文件失败")
		return
	}

	// 返回文件URL
	fileURL := fmt.Sprintf("/uploads/avatars/%s", filename)
	utils.Success(ctx, gin.H{
		"url": fileURL,
		"name": file.Filename,
	})
}
