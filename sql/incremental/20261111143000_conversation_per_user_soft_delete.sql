-- ============================================================
-- [增量·结构] 2026-11-11 会话按用户软删：conversations.user1/2_deleted_at
-- 路径: server/sql/incremental/20261111143000_conversation_per_user_soft_delete.sql
-- 适用: 已有库按时间序执行；全新库只需 init/create.sql（列已同步）
--
-- 背景：M9-03 删除会话不得影响对方消息记录。原先 Delete 物理删
-- conversations 整行，messages 外键 ON DELETE CASCADE 会一并清空对方历史。
-- 改为按参与方标记软删；列表过滤本侧已删；新消息 ClearDeletedMarks 恢复可见。
-- ============================================================

USE pet_community;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'conversations'
    AND COLUMN_NAME = 'user1_deleted_at'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE conversations ADD COLUMN user1_deleted_at DATETIME NULL COMMENT ''用户1侧软删时间（M9 按用户隔离）'' AFTER unread_count',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'conversations'
    AND COLUMN_NAME = 'user2_deleted_at'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE conversations ADD COLUMN user2_deleted_at DATETIME NULL COMMENT ''用户2侧软删时间（M9 按用户隔离）'' AFTER user1_deleted_at',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
