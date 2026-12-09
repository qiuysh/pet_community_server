package tests

import (
	"testing"
	"time"

	"pet-community/model"
	"pet-community/repository"
	"pet-community/service"
	"pet-community/tests/testutil"
	"pet-community/types"
)

func TestActivityRating_UpsertRequiresEndedAndApprovedRegistration(t *testing.T) {
	db := testutil.SetupTestDB(t)
	userRepo := repository.NewUserRepository(db)
	activityRepo := repository.NewActivityRepository(db)
	registrationRepo := repository.NewRegistrationRepository(db)
	ratingRepo := repository.NewActivityRatingRepository(db)
	srv := service.NewActivityRatingService(ratingRepo, activityRepo, registrationRepo, userRepo)

	user := &model.User{Nickname: "rater", Phone: "13800001111", Email: "rater@test.com", Status: 1}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	// 进行中：不可评
	active := &model.Activity{
		Title:       "Ongoing",
		Description: "d",
		Type:        "offline_meet",
		Status:      1,
		StartTime:   time.Now().Add(-2 * time.Hour),
		EndTime:     time.Now().Add(2 * time.Hour),
	}
	if err := db.Create(active).Error; err != nil {
		t.Fatalf("create activity: %v", err)
	}
	if err := db.Create(&model.Registration{
		ActivityID: active.ID,
		UserID:     user.ID,
		Status:     1,
		Name:       "A",
		Phone:      "13800001111",
	}).Error; err != nil {
		t.Fatalf("create registration: %v", err)
	}

	if _, err := srv.UpsertRating(user.ID, active.ID, &types.ActivityRatingUpsertRequest{Score: 5}); err == nil {
		t.Fatal("expected reject while activity ongoing")
	}

	// 已结束 + 已报名：可评；重复为更新
	ended := &model.Activity{
		Title:       "Ended",
		Description: "d",
		Type:        "offline_meet",
		Status:      1,
		StartTime:   time.Now().Add(-48 * time.Hour),
		EndTime:     time.Now().Add(-24 * time.Hour),
	}
	if err := db.Create(ended).Error; err != nil {
		t.Fatalf("create ended: %v", err)
	}
	if err := db.Create(&model.Registration{
		ActivityID: ended.ID,
		UserID:     user.ID,
		Status:     1,
		Name:       "A",
		Phone:      "13800001111",
	}).Error; err != nil {
		t.Fatalf("create ended registration: %v", err)
	}

	created, err := srv.UpsertRating(user.ID, ended.ID, &types.ActivityRatingUpsertRequest{
		Score:   4,
		Comment: "不错",
	})
	if err != nil {
		t.Fatalf("upsert create: %v", err)
	}
	if created.Score != 4 || created.Comment != "不错" {
		t.Fatalf("unexpected created rating: %+v", created)
	}

	updated, err := srv.UpsertRating(user.ID, ended.ID, &types.ActivityRatingUpsertRequest{
		Score:   5,
		Comment: "很棒",
	})
	if err != nil {
		t.Fatalf("upsert update: %v", err)
	}
	if updated.ID != created.ID {
		t.Fatalf("expected same rating id, got %d vs %d", updated.ID, created.ID)
	}
	if updated.Score != 5 || updated.Comment != "很棒" {
		t.Fatalf("unexpected updated rating: %+v", updated)
	}

	list, err := srv.ListRatings(ended.ID, user.ID, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if list.Total != 1 || list.Average != 5 || list.MyRating == nil || list.MyRating.Score != 5 {
		t.Fatalf("unexpected list: %+v", list)
	}

	// 未报名用户不可评
	outsider := &model.User{Nickname: "out", Phone: "13800002222", Email: "out@test.com", Status: 1}
	if err := db.Create(outsider).Error; err != nil {
		t.Fatalf("create outsider: %v", err)
	}
	if _, err := srv.UpsertRating(outsider.ID, ended.ID, &types.ActivityRatingUpsertRequest{Score: 3}); err == nil {
		t.Fatal("expected reject for non-registered user")
	}

	if err := srv.DeleteRating(user.ID, ended.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	listAfter, err := srv.ListRatings(ended.ID, user.ID, 1, 10)
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if listAfter.Total != 0 || listAfter.Average != 0 || listAfter.MyRating != nil {
		t.Fatalf("expected empty after delete: %+v", listAfter)
	}
}

func TestActivityInfoIncludesBannerAndRatingAggregate(t *testing.T) {
	db := testutil.SetupTestDB(t)
	activityRepo := repository.NewActivityRepository(db)
	registrationRepo := repository.NewRegistrationRepository(db)
	ratingRepo := repository.NewActivityRatingRepository(db)
	userRepo := repository.NewUserRepository(db)
	activitySrv := service.NewActivityService(
		activityRepo,
		registrationRepo,
		repository.NewSubmissionRepository(db),
		repository.NewVoteRepository(db),
		userRepo,
		ratingRepo,
	)

	info, err := activitySrv.CreateActivity(&types.ActivityCreateRequest{
		Title:       "Banner Act",
		Description: "desc",
		Type:        "online_vote",
		Cover:       "https://example.com/cover.jpg",
		Banner:      "https://example.com/banner.jpg",
		StartTime:   time.Now().Add(time.Hour).Format(time.RFC3339),
		EndTime:     time.Now().Add(2 * time.Hour).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if info.Banner != "https://example.com/banner.jpg" {
		t.Fatalf("banner not persisted: %q", info.Banner)
	}
	if info.RatingAvg != 0 || info.RatingCount != 0 {
		t.Fatalf("expected zero ratings: avg=%v count=%d", info.RatingAvg, info.RatingCount)
	}
}
