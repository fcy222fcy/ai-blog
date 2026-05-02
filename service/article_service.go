package service

import (
	"ai-blog/model"
	"ai-blog/repository"
	"errors"
	"time"
)

type ArticleService struct {
	articleRepo *repository.ArticleRepository
}

func NewArticleService(articleRepo *repository.ArticleRepository) *ArticleService {
	return &ArticleService{articleRepo: articleRepo}
}

func (s *ArticleService) CreateArticle(userID uint, req *model.CreateArticleRequest) (*model.ArticleResponse, error) {
	article := &model.Article{
		Title:      req.Title,
		Content:    req.Content,
		Summary:    req.Summary,
		CoverImage: req.CoverImage,
		Status:     req.Status,
		UserID:     userID,
		CategoryID: req.CategoryID,
	}

	if req.Status == "published" {
		now := time.Now()
		article.PublishedAt = &now
	}

	if err := s.articleRepo.Create(article); err != nil {
		return nil, err
	}

	// Load associations
	article, _ = s.articleRepo.FindByID(article.ID)
	resp := article.ToResponse()
	return &resp, nil
}

func (s *ArticleService) GetArticle(id uint) (*model.ArticleResponse, error) {
	article, err := s.articleRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("article not found")
	}

	// Increment view count
	s.articleRepo.IncrementViewCount(id)
	article.ViewCount++

	resp := article.ToResponse()
	return &resp, nil
}

func (s *ArticleService) GetArticles(page, pageSize int, status string) ([]model.ArticleResponse, int64, error) {
	articles, total, err := s.articleRepo.FindAll(page, pageSize, status)
	if err != nil {
		return nil, 0, err
	}

	var responses []model.ArticleResponse
	for _, article := range articles {
		responses = append(responses, article.ToResponse())
	}
	return responses, total, nil
}

func (s *ArticleService) GetUserArticles(userID uint, page, pageSize int) ([]model.ArticleResponse, int64, error) {
	articles, total, err := s.articleRepo.FindByUserID(userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var responses []model.ArticleResponse
	for _, article := range articles {
		responses = append(responses, article.ToResponse())
	}
	return responses, total, nil
}

func (s *ArticleService) UpdateArticle(articleID, userID uint, req *model.UpdateArticleRequest) (*model.ArticleResponse, error) {
	article, err := s.articleRepo.FindByID(articleID)
	if err != nil {
		return nil, errors.New("article not found")
	}

	if article.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	if req.Title != "" {
		article.Title = req.Title
	}
	if req.Content != "" {
		article.Content = req.Content
	}
	if req.Summary != "" {
		article.Summary = req.Summary
	}
	if req.CoverImage != "" {
		article.CoverImage = req.CoverImage
	}
	if req.Status != "" {
		article.Status = req.Status
		if req.Status == "published" && article.PublishedAt == nil {
			now := time.Now()
			article.PublishedAt = &now
		}
	}
	if req.CategoryID != nil {
		article.CategoryID = req.CategoryID
	}

	if err := s.articleRepo.Update(article); err != nil {
		return nil, err
	}

	article, _ = s.articleRepo.FindByID(articleID)
	resp := article.ToResponse()
	return &resp, nil
}

func (s *ArticleService) DeleteArticle(articleID, userID uint) error {
	article, err := s.articleRepo.FindByID(articleID)
	if err != nil {
		return errors.New("article not found")
	}

	if article.UserID != userID {
		return errors.New("unauthorized")
	}

	return s.articleRepo.Delete(articleID)
}
