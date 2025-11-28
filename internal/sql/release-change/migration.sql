-- =====================================================
-- TG Bot 数据库表结构变更 SQL
-- 生成时间: 2025-11-26
-- =====================================================

-- =====================================================
-- 第一部分: tg_bot_tokens 表新增字段
-- =====================================================

-- 1. 新增 agent_id 字段（代理 id）
ALTER TABLE `tg_bot_tokens` 
ADD COLUMN `agent_id` BIGINT NOT NULL DEFAULT 0 COMMENT '代理 id' AFTER `company_id`;

-- 2. 新增 owner_type 字段（所有者类型: 1=公司 2=代理）
ALTER TABLE `tg_bot_tokens` 
ADD COLUMN `owner_type` INT NOT NULL DEFAULT 1 COMMENT '所有者类型: 1=公司 2=代理' AFTER `agent_id`;

-- 3. 新增 bot_type 字段（Bot类型: 1=公告 2=客服 99=其他）
ALTER TABLE `tg_bot_tokens` 
ADD COLUMN `bot_type` INT NOT NULL DEFAULT 1 COMMENT 'Bot类型: 1=公告 2=客服 99=其他' AFTER `owner_type`;

-- 4. 新增 operator_id 字段（操作者 id）
ALTER TABLE `tg_bot_tokens` 
ADD COLUMN `operator_id` BIGINT NOT NULL DEFAULT 0 COMMENT '操作者 id' AFTER `status`;

-- 5. 为 tg_bot_tokens 表新增字段添加索引（可选，根据查询需求）
ALTER TABLE `tg_bot_tokens` 
ADD INDEX `idx_agent_id` (`agent_id`),
ADD INDEX `idx_owner_type` (`owner_type`),
ADD INDEX `idx_bot_type` (`bot_type`),
ADD INDEX `idx_operator_id` (`operator_id`);


-- =====================================================
-- 第二部分: tg_bot_menus 表新增字段
-- =====================================================

-- 1. 新增 agent_id 字段（代理 id）
ALTER TABLE `tg_bot_menus` 
ADD COLUMN `agent_id` BIGINT NOT NULL DEFAULT 0 COMMENT '代理 id' AFTER `company_id`;

-- 2. 新增 owner_type 字段（所有者类型: 1=公司 2=代理）
ALTER TABLE `tg_bot_menus` 
ADD COLUMN `owner_type` INT NOT NULL DEFAULT 1 COMMENT '所有者类型: 1=公司 2=代理' AFTER `agent_id`;

-- 3. 为 tg_bot_menus 表新增字段添加索引（可选，根据查询需求）
ALTER TABLE `tg_bot_menus` 
ADD INDEX `idx_agent_id` (`agent_id`),
ADD INDEX `idx_owner_type` (`owner_type`);

