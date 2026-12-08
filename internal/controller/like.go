package controller

import (
	"community/internal/service"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LikeController struct {
	likeService service.LikeService
}

func (lc *LikeController) Like(c *gin.Context) {
	userIDval, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未认证"})
		return
	}
	userID := userIDval.(uint)

	postID, err := ParsePositiveID(c.Param("post_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = lc.likeService.Like(c.Request.Context(), userID, postID)
	if err != nil {
		if errors.Is(err, service.ErrPostNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "帖子不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部出错"})
		log.Printf("用户：%d点赞帖子：%d失败：%v", userID, postID, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "点赞成功",
		"liked":   true,
	})
}
func (lc *LikeController) Unlike(c *gin.Context) {
	userIDval, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未认证"})
		return
	}
	userID := userIDval.(uint)

	postID, err := ParsePositiveID(c.Param("post_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = lc.likeService.Unlike(c.Request.Context(), userID, postID)
	if err != nil {
		if errors.Is(err, service.ErrPostNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "帖子不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部出错"})
		log.Printf("用户：%d取消点赞帖子：%d失败：%v", userID, postID, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "取消点赞成功",
		"liked":   false,
	})
}

// GetLikeStatus 获取点赞状态
func (lc *LikeController) GetLikeStatus(c *gin.Context) {
	postID, err := ParsePositiveID(c.Param("post_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//不登录则默认未点赞
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusOK, gin.H{"liked": false})
		return
	}
	userID := userIDVal.(uint)

	liked, err := lc.likeService.GetLikeStatus(userID, postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"liked": liked})
}

// GetLikeCount 获取点赞总数
func (lc *LikeController) GetLikeCount(c *gin.Context) {
	postID, err := ParsePositiveID(c.Param("post_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	count, err := lc.likeService.GetLikeCount(c.Request.Context(), postID)
	if err != nil {
		if errors.Is(err, service.ErrPostNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "帖子不存在"})
			return
		}
		log.Printf("查询点赞数量失败，post_id=%d：%v", postID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部出错"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}
