package service

import (
	"community/internal/db"
	"community/internal/model"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LikeService struct{}

// GetLikeStatus 查询用户是否已点赞
func (s *LikeService) GetLikeStatus(userID, postID uint) (bool, error) {
	var like model.Like
	err := db.DB.Where("user_id = ? AND post_id = ?", userID, postID).First(&like).Error
	if err == nil {
		return true, nil
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return false, err
}

// 从Redis获取点赞数
func (s *LikeService) GetLikeCount(ctx context.Context, postID uint) (int64, error) {
	var post model.Post
	if err := db.DB.WithContext(ctx).Select("like_count").First(&post, postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrPostNotFound
		}
		return 0, fmt.Errorf("数据库查询出错：%w", err)
	}
	return post.LikeCount, nil
}

func (s *LikeService) Like(ctx context.Context, userID, postID uint) error {
	return db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { // Transaction 管理事务；回调负责业务操作，返回错误则回滚，返回 nil 则尝试提交。
		var post model.Post
		var like model.Like
		err := tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).First(&post, postID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPostNotFound
			}
			return fmt.Errorf("数据库查询或抢锁出错：%w", err)
		}
		err = tx.Where("user_id = ? AND post_id = ?", userID, postID).First(&like).Error
		if err == nil {
			return nil
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			like = model.Like{
				UserID: userID,
				PostID: postID,
			}
			if err := tx.Create(&like).Error; err != nil {
				return fmt.Errorf("数据库插入出错：%w", err)
			}
			result := tx.Model(&model.Post{}).
				Where("id = ?", postID).
				UpdateColumn("like_count", gorm.Expr("like_count + ?", 1))
			if result.Error != nil {
				return fmt.Errorf("数据库计数加一失败：%w", result.Error)
			}
			if result.RowsAffected != 1 {
				return fmt.Errorf("数据库计数更新行数异常：期望1行，实际%d行", result.RowsAffected)
			}
			return nil
		}
		return fmt.Errorf("数据库点赞状态查询失败：%w", err)
	})
}

func (s *LikeService) Unlike(ctx context.Context, userID, postID uint) error {
	return db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 与 Like 保持相同的加锁顺序：先锁帖子，再修改点赞关系。
		var post model.Post
		err := tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).First(&post, postID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPostNotFound
			}
			return fmt.Errorf("查询或锁定帖子失败：%w", err)
		}

		// 只删除当前用户对目标帖子的点赞关系。
		result := tx.Where(
			"user_id = ? AND post_id = ?",
			userID, postID,
		).Delete(&model.Like{})

		if result.Error != nil {
			return fmt.Errorf("删除点赞关系失败：%w", result.Error)
		}
		if result.RowsAffected == 0 {
			// 本来就没有点赞，目标状态已经满足。delete删除不存在的数据时不会报错
			return nil
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf(
				"删除点赞关系行数异常：期望1行，实际%d行",
				result.RowsAffected,
			)
		}

		// 确实删除一条关系后才扣减，禁止将计数扣成负数。
		result = tx.Model(&model.Post{}).
			Where("id = ? AND like_count > 0", postID).
			UpdateColumn("like_count", gorm.Expr("like_count - ?", 1))

		if result.Error != nil {
			return fmt.Errorf("点赞计数扣减失败：%w", result.Error)
		}
		if result.RowsAffected != 1 {
			// 关系存在但计数无法扣减：返回错误，回滚刚才的删除。
			return fmt.Errorf(
				"点赞计数异常：帖子%d已删除一条点赞关系，但计数未成功扣减",
				postID,
			)
		}

		return nil
	})
}
