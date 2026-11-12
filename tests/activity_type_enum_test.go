package tests

import (
	"testing"
	"time"

	"pet-community/repository"
	"pet-community/service"
	"pet-community/tests/testutil"
	"pet-community/types"

	"github.com/gin-gonic/gin/binding"
)

// TestCreateOfflineMeetActivityCanSignIn 锁定「活动类型枚举断链」：
// 创建请求必须接受 DB/规格/签到门闸约定的 offline_meet，
// 且经 CreateActivity → Publish → GenerateQRCode 全链路可用。
// 用户症状：后台新建活动走不了线下签到。
func TestCreateOfflineMeetActivityCanSignIn(t *testing.T) {
	now := time.Now()
	req := &types.ActivityCreateRequest{
		Title:       "线下见面会",
		Description: "周末宠物乐园聚会",
		Type:        "offline_meet",
		StartTime:   now.Add(-time.Hour).Format(time.RFC3339),
		EndTime:     now.Add(2 * time.Hour).Format(time.RFC3339),
	}

	// 与 controller CreateActivity 的 ShouldBindJSON 同一套校验器
	if err := binding.Validator.ValidateStruct(req); err != nil {
		t.Fatalf(
			"创建请求应接受 type=offline_meet（与 seed/签到门闸一致），实际 binding 拒绝: %v",
			err,
		)
	}

	db := testutil.SetupTestDB(t)
	activityRepo := repository.NewActivityRepository(db)
	registrationRepo := repository.NewRegistrationRepository(db)
	activitySrv := service.NewActivityService(
		activityRepo,
		registrationRepo,
		repository.NewSubmissionRepository(db),
		repository.NewVoteRepository(db),
		repository.NewUserRepository(db),
		repository.NewActivityRatingRepository(db),
	)
	signInSrv := service.NewSignInService(
		repository.NewSignInRepository(db),
		activityRepo,
		registrationRepo,
		repository.NewUserRepository(db),
	)

	info, err := activitySrv.CreateActivity(req)
	if err != nil {
		t.Fatalf("CreateActivity(offline_meet) 失败: %v", err)
	}
	if info.Type != "offline_meet" {
		t.Fatalf("落库类型应为 offline_meet，实际: %q", info.Type)
	}
	if err := activitySrv.PublishActivity(info.ID); err != nil {
		t.Fatalf("PublishActivity 失败: %v", err)
	}

	qr, err := signInSrv.GenerateQRCode(info.ID)
	if err != nil {
		t.Fatalf("后台创建的 offline_meet 活动应能生成签到二维码，实际: %v", err)
	}
	if qr.QRCode == "" {
		t.Fatal("二维码内容不应为空")
	}
}
