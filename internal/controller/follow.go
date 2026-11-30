package controller

import (
	"community/internal/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type FollowController struct {
	followService service.FollowService
}

// ToggleFollow 关注/取消关注
func (fc *FollowController) ToggleFollow(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists { //防御性编程，防止中间件崩溃导致用户未登陆就进来了，预防接下来的类型断言panic
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未认证"})
		return
	}
	userID := userIDVal.(uint)

	targetID, err := ParsePositiveID(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	followed, err := fc.followService.ToggleFollow(userID, targetID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	msg := "关注成功"
	if !followed {
		msg = "取消关注成功"
	}
	c.JSON(http.StatusOK, gin.H{
		"message":  msg,
		"followed": followed,
	})
}

func (fc *FollowController) GetFollowings(c *gin.Context) {
	targetID, err := ParsePositiveID(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	page, size, offset, err := ParsePagination(c.Request.URL.Query())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users, total, err := fc.followService.GetFollowings(c.Request.Context(), targetID, size, offset)
	if err != nil {
		log.Printf("查询关注列表失败，user_id=%d：%v", targetID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":  users,
		"page":  page,
		"size":  size,
		"total": total,
	})
}

func (fc *FollowController) GetFollowers(c *gin.Context) {
	targetID, err := ParsePositiveID(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	page, size, offset, err := ParsePagination(c.Request.URL.Query())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users, total, err := fc.followService.GetFollowers(c.Request.Context(), targetID, size, offset)
	if err != nil {
		log.Printf("查询粉丝列表失败，user_id=%d：%v", targetID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":  users,
		"page":  page,
		"size":  size,
		"total": total,
	})
}
