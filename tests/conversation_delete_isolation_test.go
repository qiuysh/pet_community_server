package tests

import (
	"testing"

	"pet-community/model"
	"pet-community/repository"
	"pet-community/service"
	"pet-community/tests/testutil"
)

// TestDeleteConversationDoesNotAffectPeer 锁定规格 M9-03：
// 用户 A 删除会话后，会话应从 A 的列表消失，但对方 B 仍能看到会话与历史消息。
// 用户症状：物理删 conversations 整行（级联 messages），与前端「对方不受影响」矛盾。
func TestDeleteConversationDoesNotAffectPeer(t *testing.T) {
	db := testutil.SetupTestDB(t)
	conversationRepo := repository.NewConversationRepository(db)
	messageRepo := repository.NewMessageRepository(db)
	srv := service.NewMessageService(
		conversationRepo,
		messageRepo,
		repository.NewUserRepository(db),
		repository.NewBlockRepository(db),
	)

	const userA, userB uint = 11, 22

	msg, err := srv.SendMessage(userA, userB, "keep-for-peer", "text")
	if err != nil {
		t.Fatalf("发消息失败: %v", err)
	}
	conversationID := msg.ConversationID

	if err := srv.DeleteConversation(conversationID, userA); err != nil {
		t.Fatalf("A 删除会话失败: %v", err)
	}

	aList, _, err := srv.GetConversations(userA, 1, 20)
	if err != nil {
		t.Fatalf("A 拉会话列表失败: %v", err)
	}
	for _, c := range aList {
		if c.ID == conversationID {
			t.Fatal("删除后会话仍出现在 A 的列表中")
		}
	}

	bList, _, err := srv.GetConversations(userB, 1, 20)
	if err != nil {
		t.Fatalf("B 拉会话列表失败: %v", err)
	}
	found := false
	for _, c := range bList {
		if c.ID == conversationID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("A 删除会话后，B 的列表中不应丢失该会话（对方应不受影响）")
	}

	bMessages, total, err := srv.GetMessages(conversationID, userB, 1, 20)
	if err != nil {
		t.Fatalf("B 应仍能读取历史消息，实际: %v", err)
	}
	if total < 1 || len(bMessages) < 1 {
		t.Fatalf("B 应仍能看到历史消息，total=%d len=%d", total, len(bMessages))
	}

	var persisted model.Message
	if err := db.First(&persisted, msg.ID).Error; err != nil {
		t.Fatalf("消息行应保留（不可因 A 删会话被级联物理删除）: %v", err)
	}

	if _, _, err := srv.GetMessages(conversationID, userA, 1, 20); err == nil {
		t.Fatal("A 软删后不应再能按会话 ID 拉取消息")
	}

	if _, err := srv.SendMessage(userB, userA, "reappear", "text"); err != nil {
		t.Fatalf("B 再发消息失败: %v", err)
	}
	aListAfter, _, err := srv.GetConversations(userA, 1, 20)
	if err != nil {
		t.Fatalf("A 再次拉列表失败: %v", err)
	}
	restored := false
	for _, c := range aListAfter {
		if c.ID == conversationID {
			restored = true
			break
		}
	}
	if !restored {
		t.Fatal("对方再发消息后，会话应重新出现在 A 的列表中")
	}
}
