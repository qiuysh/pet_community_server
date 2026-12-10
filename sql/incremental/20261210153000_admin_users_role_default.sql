-- ============================================================
-- [增量·结构] 2026-12-10 admin_users.role 默认值归一
-- 路径: server/sql/incremental/20261210153000_admin_users_role_default.sql
-- 适用: 已有库按时间序执行；全新库只需 init/create.sql（已是 content_admin）
--
-- 背景：model/admin.go 的 GORM default 原为 'admin'（遗留超级管理员），
-- create.sql 为 'content_admin'，两个真相源不一致。统一为最小权限角色。
-- 存量 role='admin' 的行由 NormalizeRole 视同 super_admin，行为不变，不改数据。
-- 本脚本幂等，可重复执行。
-- ============================================================

USE pet_community;

SET @current_default := (
  SELECT REPLACE(IFNULL(COLUMN_DEFAULT, ''), '''', '')
  FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'admin_users'
    AND COLUMN_NAME = 'role'
);
SET @sql := IF(
  @current_default <> 'content_admin',
  'ALTER TABLE admin_users MODIFY COLUMN role VARCHAR(20) NOT NULL DEFAULT ''content_admin'' COMMENT ''角色（super_admin/content_admin/data_admin/service）''',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
