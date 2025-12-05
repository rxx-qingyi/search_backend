package controllers

import (
	"net/http"
	"strings"

	"search_backend/database"
	"search_backend/models"

	"github.com/gin-gonic/gin"
)

type BookmarkController struct{}

// GetBookmarks 获取所有收藏网站
func (bc *BookmarkController) GetBookmarks(c *gin.Context) {
	var bookmarks []models.Bookmark
	if err := database.DB.Find(&bookmarks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询收藏网站失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": bookmarks})
}

// GetBookmark 根据ID获取收藏网站
func (bc *BookmarkController) GetBookmark(c *gin.Context) {
	id := c.Param("id")
	var bookmark models.Bookmark
	if err := database.DB.First(&bookmark, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "收藏网站不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": bookmark})
}

// CreateBookmark 创建收藏网站
func (bc *BookmarkController) CreateBookmark(c *gin.Context) {
	var bookmark models.Bookmark
	if err := c.ShouldBindJSON(&bookmark); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&bookmark).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建收藏网站失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": bookmark})
}

// AddBookmark 新增收藏（别名方法，与 CreateBookmark 功能相同）
func (bc *BookmarkController) AddBookmark(c *gin.Context) {
	bc.CreateBookmark(c)
}

// SearchBookmarks 搜索收藏网站
// 支持根据关键词搜索网站名称、网址或描述
func (bc *BookmarkController) SearchBookmarks(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供搜索关键词"})
		return
	}

	var bookmarks []models.Bookmark
	searchPattern := "%" + strings.TrimSpace(keyword) + "%"
	
	// 在名称、网址和描述中搜索
	if err := database.DB.Where(
		"name LIKE ? OR url LIKE ? OR description LIKE ?",
		searchPattern,
		searchPattern,
		searchPattern,
	).Find(&bookmarks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "搜索失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": bookmarks,
		"count": len(bookmarks),
		"keyword": keyword,
	})
}

// UpdateBookmark 更新收藏网站
func (bc *BookmarkController) UpdateBookmark(c *gin.Context) {
	id := c.Param("id")
	var bookmark models.Bookmark
	if err := database.DB.First(&bookmark, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "收藏网站不存在"})
		return
	}

	if err := c.ShouldBindJSON(&bookmark); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Save(&bookmark).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新收藏网站失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": bookmark})
}

// DeleteBookmark 删除收藏网站
func (bc *BookmarkController) DeleteBookmark(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.Bookmark{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除收藏网站失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "收藏网站删除成功"})
}

