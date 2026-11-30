package model

import "time"

type Follow struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	FollowerID  uint      `json:"follower_id" gorm:"not null;index:idx_follow_pair,unique;index:idx_follows_following_follower,priority:2"`  //正向索引的顺序由声明先后顺序决定，反向索引则需要指定优先级
	FollowingID uint      `json:"following_id" gorm:"not null;index:idx_follow_pair,unique;index:idx_follows_following_follower,priority:1"` //通过两个ID生成新的联合索引(follower_id, following_id)
	CreatedAt   time.Time `json:"created_at"`
}
