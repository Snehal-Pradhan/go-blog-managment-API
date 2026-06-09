package article_service

import (
	"encoding/json"

	"my-gin-example/models"
	"my-gin-example/pkg/gredis"
	"my-gin-example/service/cache_service"
)

type Article struct {
	ID            int
	TagID         int
	Title         string
	Desc          string
	Content       string
	CoverImageUrl string
	CreatedBy     string
	ModifiedBy    string
	State         int

	PageNum  int
	PageSize int
}

func (a *Article) ExistByID() (bool, error) {
	return models.ExistArticleByID(a.ID), nil
}

func (a *Article) Add() error {
	models.AddArticle(map[string]interface{}{
		"tag_id":          a.TagID,
		"title":           a.Title,
		"desc":            a.Desc,
		"content":         a.Content,
		"created_by":      a.CreatedBy,
		"cover_image_url": a.CoverImageUrl,
		"state":           a.State,
	})
	return nil
}

func (a *Article) Edit() error {
	models.EditArticle(a.ID, map[string]interface{}{
		"tag_id":          a.TagID,
		"title":           a.Title,
		"desc":            a.Desc,
		"content":         a.Content,
		"modified_by":     a.ModifiedBy,
		"cover_image_url": a.CoverImageUrl,
		"state":           a.State,
	})
	return nil
}

func (a *Article) Delete() error {
	models.DeleteArticle(a.ID)
	return nil
}

func (a *Article) Get() (models.Article, error) {
	cache := cache_service.Article{ID: a.ID}
	key := cache.GetArticleKey()

	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err == nil {
			var article models.Article
			json.Unmarshal(data, &article)
			return article, nil
		}
	}

	article := models.GetArticle(a.ID)
	gredis.Set(key, article, 3600)
	return article, nil
}

func (a *Article) GetAll() ([]models.Article, error) {
	cache := cache_service.Article{
		ID:       a.ID,
		TagID:    a.TagID,
		State:    a.State,
		PageNum:  a.PageNum,
		PageSize: a.PageSize,
	}
	key := cache.GetArticlesKey()

	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err == nil {
			var articles []models.Article
			json.Unmarshal(data, &articles)
			return articles, nil
		}
	}

	articles := models.GetArticles(a.PageNum, a.PageSize, a.getMaps())
	gredis.Set(key, articles, 3600)
	return articles, nil
}

func (a *Article) Count() (int, error) {
	return models.GetArticleTotal(a.getMaps()), nil
}

func (a *Article) getMaps() map[string]interface{} {
	maps := make(map[string]interface{})
	maps["deleted_on"] = 0
	if a.State >= 0 {
		maps["state"] = a.State
	}
	if a.TagID > 0 {
		maps["tag_id"] = a.TagID
	}
	return maps
}
