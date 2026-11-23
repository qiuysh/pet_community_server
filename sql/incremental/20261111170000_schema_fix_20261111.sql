-- ============================================================
-- 2026-11-11 schema 收口合集（幂等，可重复执行）
-- 路径: server/sql/incremental/20261111170000_schema_fix_20261111.sql
-- 整合日期: 2026-11-23
--
-- 本文件由以下同日增量按时间序整合而成（各节正文逐字保留，含 USE；
-- 节内路径注释仅作追溯）：
--   20261111143000_conversation_per_user_soft_delete.sql → 第一节
--   20261111161000_posts_drafts_coordinates.sql          → 第二节
--   20261111170000_activity_banner_ratings.sql            → 第三节
--   （原分文件已删除；曾按分文件执行过的库，本合集为幂等空跑，可跳过。）
--
-- 适用对象：已有库按时间序执行；全新库只需 init/create.sql（列/表已同步进去）。
-- ============================================================

-- ############################################################
-- 一、会话按用户软删：conversations.user1/2_deleted_at（M9-03）
-- （原 20261111143000_conversation_per_user_soft_delete.sql）
-- ############################################################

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

-- ############################################################
-- 二、动态/草稿坐标：latitude / longitude（R14/D6）
-- （原 20261111161000_posts_drafts_coordinates.sql）
-- ############################################################

-- ============================================================
-- [增量·结构] 2026-11-11 动态/草稿坐标：latitude / longitude（R14/D6）
-- 路径: server/sql/incremental/20261111161000_posts_drafts_coordinates.sql
-- 适用: 已有库按时间序执行；全新库只需 init/create.sql
-- ============================================================

USE pet_community;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'posts' AND COLUMN_NAME = 'latitude'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE posts ADD COLUMN latitude DECIMAL(10,7) NULL COMMENT ''纬度（R14/D6，可空）'' AFTER location',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'posts' AND COLUMN_NAME = 'longitude'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE posts ADD COLUMN longitude DECIMAL(10,7) NULL COMMENT ''经度（R14/D6，可空）'' AFTER latitude',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'drafts' AND COLUMN_NAME = 'latitude'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE drafts ADD COLUMN latitude DECIMAL(10,7) NULL COMMENT ''纬度（R14/D6，可空）'' AFTER location',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'drafts' AND COLUMN_NAME = 'longitude'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE drafts ADD COLUMN longitude DECIMAL(10,7) NULL COMMENT ''经度（R14/D6，可空）'' AFTER latitude',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- ############################################################
-- 三、活动 Banner + 星评表（R12）
-- （原 20261111170000_activity_banner_ratings.sql）
-- ############################################################

-- ============================================================
-- [增量·结构] 2026-11-11 活动 Banner + 星评表（R12）
-- 路径: server/sql/incremental/20261111170000_activity_banner_ratings.sql
-- 适用: 已有库按时间序执行；全新库只需 init/create.sql
-- ============================================================

USE pet_community;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'activities' AND COLUMN_NAME = 'banner'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE activities ADD COLUMN banner VARCHAR(255) NULL COMMENT ''活动详情横幅（空则回落封面）'' AFTER cover',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

CREATE TABLE IF NOT EXISTS activity_ratings (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT 'ID（主键）',
    activity_id BIGINT UNSIGNED NOT NULL COMMENT '活动ID（外键）',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID（外键）',
    score TINYINT NOT NULL COMMENT '评分（1~5）',
    comment VARCHAR(200) COMMENT '一句评价',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_activity_ratings_activity_user (activity_id, user_id),
    INDEX idx_activity_ratings_activity_id (activity_id),
    INDEX idx_activity_ratings_user_id (user_id),
    FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动星评表（用户评价，≠官方回顾）';
