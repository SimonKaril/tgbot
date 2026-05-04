-- =====================================================
-- TG Bot 数据库表结构变更 SQL
-- 生成时间: 2026-05-04
-- =====================================================
ALTER TABLE `tg_bot_menu_contents`
ADD COLUMN `sub_title` JSON DEFAULT (json_array()) NULL COMMENT '子菜单标题(多语言)' AFTER `content`;