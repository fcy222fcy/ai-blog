package model

import (
	"time"

	"gorm.io/gorm"
)

type Article struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	Title       string         `gorm:"size:200;not null" json:"title"`
	Content     string         `gorm:"type:longtext" json:"content"`
	Summary     string         `gorm:"size:500" json:"summary"`
	CoverImage  string         `gorm:"size:255" json:"cover_image"`
	Status      string         `gorm:"size:20;default:'draft'" json:"status"`
	ViewCount   int64          `gorm:"default:0" json:"view_count"`
	UserID      uint           `json:"user_id"`
	User        User           `json:"user,omitempty"`
	CategoryID  *uint          `json:"category_id,omitempty"`
	Category    *Category      `json:"category,omitempty"`
	Tags        []Tag          `gorm:"many2many:article_tags;" json:"tags,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
}

type Category struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"uniqueIndex;size:50;not null" json:"name"`
	Description string    `gorm:"size:200" json:"description"`
	Articles    []Article `json:"articles,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Tag struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Name      string    `gorm:"uniqueIndex;size:50;not null" json:"name"`
	Articles  []Article `gorm:"many2many:article_tags;" json:"articles,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateArticleRequest struct {
	Title      string `json:"title" binding:"required,max=200"`
	Content    string `json:"content"`
	Summary    string `json:"summary"`
	CoverImage string `json:"cover_image"`
	Status     string `json:"status"`
	CategoryID *uint  `json:"category_id"`
	TagIDs     []uint `json:"tag_ids"`
}

type UpdateArticleRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	Summary    string `json:"summary"`
	CoverImage string `json:"cover_image"`
	Status     string `json:"status"`
	CategoryID *uint  `json:"category_id"`
	TagIDs     []uint `json:"tag_ids"`
}

type ArticleResponse struct {
	ID          uint         `json:"id"`
	Title       string       `json:"title"`
	Content     string       `json:"content"`
	Summary     string       `json:"summary"`
	CoverImage  string       `json:"cover_image"`
	Status      string       `json:"status"`
	ViewCount   int64        `json:"view_count"`
	UserID      uint         `json:"user_id"`
	User        UserResponse `json:"user"`
	CategoryID  *uint        `json:"category_id,omitempty"`
	Category    *Category    `json:"category,omitempty"`
	Tags        []Tag        `json:"tags"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	PublishedAt *time.Time   `json:"published_at,omitempty"`
}

func (a *Article) ToResponse() ArticleResponse {
	resp := ArticleResponse{
		ID:         a.ID,
		Title:      a.Title,
		Content:    a.Content,
		Summary:    a.Summary,
		CoverImage: a.CoverImage,
		Status:     a.Status,
		ViewCount:  a.ViewCount,
		UserID:     a.UserID,
		CategoryID: a.CategoryID,
		Category:   a.Category,
		Tags:       a.Tags,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
		PublishedAt: a.PublishedAt,
	}
	if a.User.ID != 0 {
		resp.User = a.User.ToResponse()
	}
	return resp
}
