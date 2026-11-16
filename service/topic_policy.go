package service

import (
	"errors"
	"time"

	"pet-community/config"
	"pet-community/model"
)

// TopicCreateMinLevel 创建话题最低等级（规格 §4.3 / T5）
const TopicCreateMinLevel = 5

// TopicCreateDailyLimit 同一用户每日可创建话题上限
const TopicCreateDailyLimit = 3

// EnsureUserCanCreateTopic 等级门禁：未达 Lv 或查不到等级均拒绝
func EnsureUserCanCreateTopic(userID uint) error {
	var level model.UserLevel
	if err := config.DB.Where("user_id = ?", userID).First(&level).Error; err != nil || level.Level < TopicCreateMinLevel {
		return errors.New("需达到 Lv5 才可申请创建话题")
	}
	return nil
}

// EnsureDailyTopicCreateQuota 每日创建额度
func EnsureDailyTopicCreateQuota(userID uint) error {
	var count int64
	today := time.Now().Format("2006-01-02")
	config.DB.Model(&model.Topic{}).Where("creator_id = ? AND DATE(created_at) = ?", userID, today).Count(&count)
	if count >= TopicCreateDailyLimit {
		return errors.New("每天最多创建3个话题")
	}
	return nil
}
