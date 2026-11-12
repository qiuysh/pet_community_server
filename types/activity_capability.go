package types

// 活动类型能力：与 DB activity_types / 签到·相册门闸 / 前端 getActivityCapabilities 对齐。

const (
	ActivityTypeOnlineVote    = "online_vote"
	ActivityTypeOnlineCollect = "online_collect"
	ActivityTypeOfflineMeet   = "offline_meet"
	ActivityTypeAdopt         = "adopt"
	// 历史创建别名（仍可能存在于库中）
	ActivityTypeVoting     = "voting"
	ActivityTypeContest    = "contest"
	ActivityTypeCollection = "collection"
)

// IsOfflineMeetActivity 线下签到 / 相册仅对此类型开放。
func IsOfflineMeetActivity(activityType string) bool {
	return activityType == ActivityTypeOfflineMeet
}

// IsSubmissionActivity 可投稿与作品列表（含历史别名）。
func IsSubmissionActivity(activityType string) bool {
	switch activityType {
	case ActivityTypeOnlineVote, ActivityTypeOnlineCollect,
		ActivityTypeVoting, ActivityTypeContest, ActivityTypeCollection:
		return true
	default:
		return false
	}
}
