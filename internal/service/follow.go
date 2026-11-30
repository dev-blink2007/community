package service

import (
	"community/internal/db"
	"community/internal/model"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type FollowService struct{}

// ToggleFollow 关注/取消关注
func (s *FollowService) ToggleFollow(followerID, followingID uint) (bool, error) {
	if followerID == followingID {
		return false, errors.New("不能关注自己")
	}

	var follow model.Follow
	err := db.DB.Where("follower_id = ? AND following_id = ?", followerID, followingID).First(&follow).Error

	if err == nil {
		//已关注--取关
		if err := db.DB.Delete(&follow).Error; err != nil {
			return false, err
		}
		return false, nil
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		//未关注==关注
		follow = model.Follow{
			FollowerID:  followerID,
			FollowingID: followingID,
		}
		if err := db.DB.Create(&follow).Error; err != nil {
			return false, err
		}
		return true, nil
	}
	return false, err
}

// GetFollowings 获取用户关注的人。
func (s *FollowService) GetFollowings(ctx context.Context, userID uint, limit, offset int) ([]model.User, int64, error) {
	query := db.DB.WithContext(ctx).Table("users").
		Joins("INNER JOIN follows ON users.id = follows.following_id").
		Where("follows.follower_id = ?", userID)
	return listFollowUsers(query, "follows.following_id ASC", limit, offset)
}

// GetFollowers 获取关注该用户的人。
func (s *FollowService) GetFollowers(ctx context.Context, userID uint, limit, offset int) ([]model.User, int64, error) {
	query := db.DB.WithContext(ctx).Table("users").
		Joins("INNER JOIN follows ON users.id = follows.follower_id").
		Where("follows.following_id = ?", userID)
	return listFollowUsers(query, "follows.follower_id ASC", limit, offset)
}

func listFollowUsers(query *gorm.DB, order string, limit, offset int) ([]model.User, int64, error) {
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil { //Session(&gorm.Session{}) 会基于当前 query 克隆一份独立的查询状态
		return nil, 0, fmt.Errorf("统计关注关系用户数失败：%w", err)
	}

	users := make([]model.User, 0)
	if err := query.Select("users.id, users.username, users.created_at, users.updated_at").
		Order(order).Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("查询关注关系用户列表失败：%w", err)
	}
	return users, total, nil
}
