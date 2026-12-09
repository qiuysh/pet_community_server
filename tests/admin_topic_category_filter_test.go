package tests

import (
	"testing"

	"pet-community/model"
	"pet-community/repository"
	"pet-community/service"
	"pet-community/tests/testutil"
	"pet-community/types"
)

// TestListPendingTopicsCategoryFilter 回归后台话题列表无法按分类筛选的问题。
func TestListPendingTopicsCategoryFilter(t *testing.T) {
	db := testutil.SetupTestDB(t)
	if err := db.Create(&[]model.Topic{
		{Name: "日常话题", CategoryID: 1, Status: 0},
		{Name: "健康话题", CategoryID: 2, Status: 0},
		{Name: "未分类话题", Status: 0},
		{Name: "已通过话题", CategoryID: 1, Status: 1},
	}).Error; err != nil {
		t.Fatalf("seed topics: %v", err)
	}

	repo := repository.NewAdminRepository(db)

	topics, total, err := repo.ListPendingTopics(1, 20, 1)
	if err != nil {
		t.Fatalf("list by category: %v", err)
	}
	if total != 1 || len(topics) != 1 || topics[0].Name != "日常话题" {
		t.Fatalf("category=1 got total=%d topics=%v, want 1 条日常话题", total, topics)
	}

	topics, total, err = repo.ListPendingTopics(1, 20, 0)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if total != 3 || len(topics) != 3 {
		t.Fatalf("category=0 got total=%d len=%d, want 3 条待审核话题", total, len(topics))
	}
}

// TestGetPendingReviewsCategoryFilter 验证待审核话题列表返回分类名，且未知分类返回空列表。
func TestGetPendingReviewsCategoryFilter(t *testing.T) {
	db := testutil.SetupTestDB(t)
	if err := db.Create(&model.TopicCategory{ID: 1, Name: "日常分享", Status: 1}).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	user := &model.User{Nickname: "话题作者"}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := db.Create(&[]model.Topic{
		{Name: "带分类话题", CategoryID: 1, CreatorID: user.ID, Status: 0},
		{Name: "未分类话题", CreatorID: user.ID, Status: 0},
	}).Error; err != nil {
		t.Fatalf("seed topics: %v", err)
	}

	svc := service.NewAdminReviewService(repository.NewAdminRepository(db), repository.NewUserRepository(db))
	svc.SetTopicCategoryRepository(repository.NewTopicCategoryRepository(db))

	res, err := svc.GetPendingReviews(types.PendingReviewQuery{
		ReviewType: "topic", CategoryID: 1, Page: 1, PageSize: 20,
	})
	if err != nil {
		t.Fatalf("get pending reviews: %v", err)
	}
	if len(res.List) != 1 || res.List[0].CategoryName != "日常分享" {
		t.Fatalf("filtered list = %+v, want 1 条带分类名的话题", res.List)
	}

	res, err = svc.GetPendingReviews(types.PendingReviewQuery{
		ReviewType: "topic", CategoryID: 99, Page: 1, PageSize: 20,
	})
	if err != nil {
		t.Fatalf("get pending reviews with unknown category: %v", err)
	}
	if len(res.List) != 0 || res.Total != 0 {
		t.Fatalf("unknown category got total=%d list=%+v, want empty", res.Total, res.List)
	}
}
