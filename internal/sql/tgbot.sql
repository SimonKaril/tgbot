-- tgBot基础信息表：存储tgBot基本信息（包括token、公司id、欢迎语、描述）
DROP TABLE if EXISTS `tg_bot_tokens`;
CREATE TABLE `tg_bot_tokens`
(
    `id`               BIGINT AUTO_INCREMENT COMMENT 'id',
    `company_id`       BIGINT       DEFAULT 0    NOT NULL COMMENT '公司 id',
    `bot_name`         VARCHAR(126) DEFAULT ''   NOT NULL COMMENT 'bot 名称',
    `bot_token`        VARCHAR(126) DEFAULT ''   NOT NULL COMMENT 'bot token',
    `description`      varchar(512) DEFAULT ''   NOT NULL comment 'tgBot描述',
    `def_lang`         varchar(16)  DEFAULT 'zh' NOT NULL comment '默认语言',
    `welcome_switch`   TINYINT      DEFAULT 1    NOT NULL COMMENT '欢迎语开关: 1=启用 2=禁用',
    `main_menu_switch` TINYINT      DEFAULT 1    NOT NULL COMMENT '主菜单开关: 1=启用 2=禁用',
    `welcome_content`  JSON         DEFAULT (json_array()) NULL  comment '欢迎语',
    `status`           TINYINT      DEFAULT 1    NOT NULL COMMENT '状态: 1=启用 2=禁用',
    `created_at`       bigint                    NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`       bigint                    NOT NULL DEFAULT 0 COMMENT '更新时间',
    `create_by`        bigint       DEFAULT NULL COMMENT '创建者',
    `update_by`        bigint       DEFAULT NULL COMMENT '更新者',
    PRIMARY KEY (`id`),
    INDEX              `idx_company_id` (`company_id`),
    UNIQUE KEY `uk_bot_token` (`bot_token`)
) COMMENT '公司 tg bot token 表';

-- 菜单表：存储所有菜单项（包括主菜单和子菜单）
DROP TABLE if EXISTS `tg_bot_menus`;
CREATE TABLE `tg_bot_menus`
(
    `id`         BIGINT AUTO_INCREMENT COMMENT '菜单ID',
    `name`       VARCHAR(126)            NOT NULL COMMENT '菜单名称',
    `parent_id`  BIGINT       DEFAULT 0  NOT NULL COMMENT '父菜单ID，0表示主菜单',
    `type`       TINYINT      DEFAULT 1  NOT NULL COMMENT '菜单类型：1=信息，2=子菜单，3=网页链接',
    `sort_order` INT          DEFAULT 1  NOT NULL COMMENT '菜单顺序（所在行）',
    `sort_by`    INT          DEFAULT 0  NOT NULL COMMENT '排序',
    `enabled`    TINYINT      DEFAULT 1  NOT NULL COMMENT '是否启用：1=启用，2=禁用',
    `bot_token`  VARCHAR(126) DEFAULT '' NOT NULL COMMENT '关联的机器人token ID',
    `company_id` BIGINT       DEFAULT 0  NOT NULL COMMENT '公司 id',
    `menus`      JSON         DEFAULT (JSON_ARRAY()) NULL COMMENT '菜单层级',
    `created_at` bigint                  NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` bigint                  NOT NULL DEFAULT 0 COMMENT '更新时间',
    `create_by`  bigint       DEFAULT NULL COMMENT '创建者',
    `update_by`  bigint       DEFAULT NULL COMMENT '更新者',
    PRIMARY KEY (`id`),
    INDEX        `idx_parent_id` (`parent_id`),
    INDEX        `idx_company_id` (`company_id`)
) COMMENT '电报机器人菜单表';

-- 菜单内容表：存储不同类型菜单的具体内容
DROP TABLE if EXISTS `tg_bot_menu_contents`;
CREATE TABLE `tg_bot_menu_contents`
(
    `id`           BIGINT AUTO_INCREMENT COMMENT '内容ID',
    `menu_id`      BIGINT          DEFAULT 1 NOT NULL COMMENT '关联的菜单ID',
    `content_type` TINYINT         DEFAULT 1 NOT NULL COMMENT '内容类型：1=信息，2=子菜单，3=网页链接',
    `content`      JSON            DEFAULT (json_array()) NULL COMMENT '菜单内容：对于信息类型存储文本内容，对于网页链接类型存储URL',
    `created_at`   bigint NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`   bigint NOT NULL DEFAULT 0 COMMENT '更新时间',
    `create_by`    bigint          DEFAULT NULL COMMENT '创建者',
    `update_by`    bigint          DEFAULT NULL COMMENT '更新者',
    PRIMARY KEY (`id`),
    INDEX          `idx_menu_id` (`menu_id`)
) COMMENT '电报机器人菜单内容表';

-- 功能信息表：存储预定义的功能信息类型
DROP TABLE if EXISTS `tg_bot_function_types`;
CREATE TABLE `tg_bot_function_types`
(
    `id`                   BIGINT AUTO_INCREMENT COMMENT '功能ID',
    `function_key`         VARCHAR(50)     DEFAULT '' NOT NULL COMMENT '功能键名，如getUserID',
    `function_name`        VARCHAR(126)    DEFAULT '' NOT NULL COMMENT '功能显示名称',
    `function_description` VARCHAR(256)    DEFAULT '' COMMENT '功能描述',
    `created_at`           bigint NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`           bigint NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `idx_function_key` (`function_key`)
) COMMENT '电报机器人功能信息类型表';
