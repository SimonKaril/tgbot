ALTER TABLE `tg_bot_menus`
    ADD COLUMN `menus` JSON DEFAULT (JSON_ARRAY()) NULL COMMENT '菜单层级' AFTER `company_id`;
UPDATE tg_bot_menus
SET menus =
        CASE
            WHEN parent_id > 0 THEN JSON_ARRAY(parent_id, id)
            WHEN parent_id = 0 THEN JSON_ARRAY(id)
            END
WHERE id > 0;