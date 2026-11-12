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
