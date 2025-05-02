ALTER TABLE `tg_bot_tokens`
ADD COLUMN `create_by` bigint DEFAULT NULL COMMENT '创建者',
ADD COLUMN `update_by` bigint DEFAULT NULL COMMENT '更新者';

ALTER TABLE `tg_bot_menus`
ADD COLUMN `create_by` bigint DEFAULT NULL COMMENT '创建者',
ADD COLUMN `update_by` bigint DEFAULT NULL COMMENT '更新者';

ALTER TABLE `tg_bot_menu_contents`
ADD COLUMN `create_by` bigint DEFAULT NULL COMMENT '创建者',
ADD COLUMN `update_by` bigint DEFAULT NULL COMMENT '更新者';