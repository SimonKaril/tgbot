ALTER TABLE `tg_bot_menus`
    ADD COLUMN `menus` JSON DEFAULT (JSON_ARRAY()) NULL COMMENT '菜单层级' AFTER `company_id`;
UPDATE tg_bot_menus
SET menus = JSON_ARRAY(parent_id)
WHERE parent_id > 0;