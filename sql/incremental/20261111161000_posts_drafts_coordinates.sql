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
