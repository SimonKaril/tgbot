-- =====================================================
-- TG Bot 数据库表结构变更 SQL
-- 生成时间: 2025-11-26
-- =====================================================

-- =====================================================
-- 第一部分: tg_bot_tokens 表新增字段
-- =====================================================

-- tgbot 添加代理、拥有者类型、bot类型、操作者id
ALTER TABLE `tg_bot_tokens`
ADD COLUMN `agent_id` BIGINT NOT NULL DEFAULT 0 COMMENT '代理 id' AFTER `company_id`,
ADD COLUMN `owner_type` INT NOT NULL DEFAULT 1 COMMENT '所有者类型: 1=公司 2=代理' AFTER `agent_id`,
ADD COLUMN `bot_type` INT NOT NULL DEFAULT 2 COMMENT 'Bot类型: 1=公告 2=客服 99=其他' AFTER `owner_type`,
ADD COLUMN `operator_id` BIGINT NOT NULL DEFAULT 0 COMMENT '操作者 id' AFTER `status`,
ADD INDEX `idx_agent_id` (`agent_id`),
ADD INDEX `idx_operator_id` (`operator_id`);

ALTER TABLE tg_bot_tokens ADD COLUMN update_by_account VARCHAR(64) NOT NULL DEFAULT '' COMMENT '更新者账号';


-- =====================================================
-- 第二部分: tg_bot_menus 表新增字段
-- =====================================================

-- tg_bot_menus 添加代理id所有者类型
ALTER TABLE `tg_bot_menus` 
ADD COLUMN `agent_id` BIGINT NOT NULL DEFAULT 0 COMMENT '代理 id' AFTER `company_id`,
ADD COLUMN `owner_type` INT NOT NULL DEFAULT 1 COMMENT '所有者类型: 1=公司 2=代理' AFTER `agent_id`,
ADD INDEX `idx_agent_id` (`agent_id`);

