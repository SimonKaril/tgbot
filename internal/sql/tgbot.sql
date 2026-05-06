-- tgBot基础信息表：存储tgBot基本信息（包括token、公司id、欢迎语、描述）
DROP TABLE if EXISTS `tg_bot_tokens`;
CREATE TABLE `tg_bot_tokens` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT 'id',
  `company_id` bigint NOT NULL DEFAULT '0' COMMENT '公司 id',
  `agent_id` bigint NOT NULL DEFAULT '0' COMMENT '代理 id',
  `owner_type` int NOT NULL DEFAULT '1' COMMENT '所有者类型: 1=公司 2=代理',
  `bot_type` int NOT NULL DEFAULT '2' COMMENT 'Bot类型: 1=公告 2=客服 3 推送 99=其他',
  `bot_name` varchar(126) NOT NULL DEFAULT '' COMMENT 'bot 名称',
  `bot_token` varchar(126) NOT NULL DEFAULT '' COMMENT 'bot token',
  `description` varchar(2000) NOT NULL DEFAULT '' COMMENT 'tgBot描述',
  `def_lang` varchar(16) NOT NULL DEFAULT 'zh' COMMENT '默认语言',
  `welcome_switch` tinyint NOT NULL DEFAULT '1' COMMENT '欢迎语开关: 1=启用 2=禁用',
  `main_menu_switch` tinyint NOT NULL DEFAULT '1' COMMENT '主菜单开关: 1=启用 2=禁用',
  `welcome_content` json DEFAULT (json_array()) COMMENT '欢迎语',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态: 1=启用 2=禁用',
  `created_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
  `updated_at` bigint NOT NULL DEFAULT '0' COMMENT '更新时间',
  `create_by` bigint DEFAULT NULL COMMENT '创建者',
  `update_by` bigint DEFAULT NULL COMMENT '更新者',
  `update_by_account` varchar(64) NOT NULL DEFAULT '' COMMENT '更新者账号',
  PRIMARY KEY (`id`),
  KEY `idx_company_id` (`company_id`),
  KEY `idx_agent_id` (`agent_id`)
) ENGINE = InnoDB AUTO_INCREMENT = 1 DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '公司 tg bot token 表'

-- 菜单表：存储所有菜单项（包括主菜单和子菜单）
CREATE TABLE `tg_bot_menus` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '菜单ID',
  `name` varchar(126) NOT NULL COMMENT '菜单名称',
  `parent_id` bigint NOT NULL DEFAULT '0' COMMENT '父菜单ID，0表示主菜单',
  `type` tinyint NOT NULL DEFAULT '1' COMMENT '菜单类型：1=信息，2=子菜单，3=网页链接',
  `sort_order` int NOT NULL DEFAULT '1' COMMENT '菜单顺序（所在行）',
  `sort_by` int NOT NULL DEFAULT '0' COMMENT '排序',
  `enabled` tinyint NOT NULL DEFAULT '1' COMMENT '是否启用：1=启用，2=禁用',
  `bot_id` bigint NOT NULL DEFAULT '0' COMMENT '机器人ID',
  `bot_token` varchar(126) NOT NULL DEFAULT '' COMMENT '关联的机器人token ID',
  `company_id` bigint NOT NULL DEFAULT '0' COMMENT '公司 id',
  `agent_id` bigint NOT NULL DEFAULT '0' COMMENT '代理 id',
  `owner_type` int NOT NULL DEFAULT '1' COMMENT '所有者类型: 1=公司 2=代理',
  `menus` json DEFAULT (json_array()) COMMENT '菜单层级',
  `created_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
  `updated_at` bigint NOT NULL DEFAULT '0' COMMENT '更新时间',
  `create_by` bigint DEFAULT NULL COMMENT '创建者',
  `update_by` bigint DEFAULT NULL COMMENT '更新者',
  PRIMARY KEY (`id`),
  KEY `idx_parent_id` (`parent_id`),
  KEY `idx_company_id` (`company_id`),
  KEY `idx_agent_id` (`agent_id`)
) ENGINE = InnoDB AUTO_INCREMENT = 425 DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '电报机器人菜单表'

-- 菜单内容表：存储不同类型菜单的具体内容
DROP TABLE if EXISTS `tg_bot_menu_contents`;
CREATE TABLE `tg_bot_menu_contents`
(
    `id`           BIGINT AUTO_INCREMENT COMMENT '内容ID',
    `menu_id`      BIGINT          DEFAULT 1 NOT NULL COMMENT '关联的菜单ID',
    `content_type` TINYINT         DEFAULT 1 NOT NULL COMMENT '内容类型：1=信息，2=子菜单，3=网页链接',
    `content`      JSON            DEFAULT (json_array()) NULL COMMENT '菜单内容：对于信息类型存储文本内容，对于网页链接类型存储URL',
    `sub_title`        JSON            DEFAULT (json_array()) NULL COMMENT '子菜单标题(多语言)',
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

-- 推送额外信息表：
DROP TABLE if EXISTS `tg_bot_push_extra`;
CREATE TABLE `tg_bot_push_extra`
(
    `id`         BIGINT AUTO_INCREMENT COMMENT 'id',
    `bot_id`        BIGINT DEFAULT 0   NOT NULL COMMENT 'bot id',
    `receiver_type`    TINYINT      DEFAULT 1  NOT NULL COMMENT '接收者类型: 1=tg账号 2=tg群组',
    `receiver_ids` JSON         DEFAULT (json_array()) NULL COMMENT '接收者列表',
    `content_type`    TINYINT      DEFAULT 1  NOT NULL COMMENT '内容类型: 1=文本 2=图片 3=视频 4=语音 5=文件',
    `push_content` JSON         NOT NULL DEFAULT (json_object()) NULL COMMENT '推送内容',
    `push_cycle`    TINYINT      DEFAULT 1  NOT NULL COMMENT '推送周期: 1-小时 2-天',
    `publish_time_zone` varchar(126) NOT NULL DEFAULT '' COMMENT '推送时区',
    `publish_time` int NOT NULL DEFAULT 0 COMMENT '推送时间(小时) 0-23',
    `created_at` bigint NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` bigint NOT NULL DEFAULT 0 COMMENT '更新时间',
    `create_by`  bigint       DEFAULT NULL COMMENT '创建者',
    `update_by`  bigint       DEFAULT NULL COMMENT '更新者',
    PRIMARY KEY (`id`),
    INDEX `idx_bot_id` (`bot_id`)
) COMMENT '电报机器人推送额外信息表';

-- 推送内容表：
DROP TABLE if EXISTS `tg_bot_push_contents`;
CREATE TABLE `tg_bot_push_contents`
(
    `id` BIGINT AUTO_INCREMENT COMMENT 'id',
    `category` TINYINT      DEFAULT 1  NOT NULL COMMENT '分类: 1=运营 2=财务 3=投注 4=注册登录',
    `category_name` VARCHAR(126) NOT NULL DEFAULT '' COMMENT '分类名称',
    `category_sort_order` int NOT NULL DEFAULT 0 COMMENT '分类排序',
    `title` VARCHAR(126) NOT NULL DEFAULT '' COMMENT '标题',
    `title_sort_order` int NOT NULL DEFAULT 0 COMMENT '标题排序',
    `status` TINYINT      DEFAULT 1  NOT NULL COMMENT '状态: 1=启用 2=禁用',
    `created_at` bigint NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` bigint NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`)
) COMMENT '电报机器人推送内容表';

-- 推送接收者表：
drop table if exists `tg_bot_push_receivers`;
CREATE TABLE `tg_bot_push_receivers`
(
    `id` BIGINT AUTO_INCREMENT COMMENT 'id',
    `receiver_type` TINYINT      DEFAULT 1  NOT NULL COMMENT '接收者类型: 1=tg账号 2=tg群组',
    `receiver_name` varchar(126) NOT NULL DEFAULT '' COMMENT '接收者名称',
    `receiver_tg_id` bigint NOT NULL DEFAULT 0 COMMENT '接收者tg id',
    `created_at` bigint NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` bigint NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_receiver_tg_id` (`receiver_tg_id`)
) COMMENT '电报机器人推送接收者表';
--TG Bot 充值配置明细表
CREATE TABLE IF NOT EXISTS `tg_bot_recharge_configs` (
                                                         `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                                                         `bot_id` bigint NOT NULL DEFAULT '0' COMMENT '关联的 tg_bot_tokens 表的 id',
                                                         `company_id` bigint NOT NULL DEFAULT '0' COMMENT '公司 id',
                                                         `wallet_type` varchar(16) NOT NULL DEFAULT '' COMMENT '钱包类型: CNY, USDT',
    `channel_type` tinyint NOT NULL DEFAULT '1' COMMENT '通道类型: 1=自营通道 2=三方通道',
    `deposit_config_id` bigint NOT NULL DEFAULT '0' COMMENT '对应充值配置ID(关联具体的支付配置表)',
    `pay_mode` varchar(32) NOT NULL DEFAULT '' COMMENT '支付类型/模式',
    `alias_name` varchar(126) NOT NULL DEFAULT '' COMMENT '前台别名(TG界面按钮显示的名称)',
    `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序: 数值越小越靠前',
    `operator_id` bigint NOT NULL DEFAULT '0' COMMENT '最后操作者 id',
    `created_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
    `updated_at` bigint NOT NULL DEFAULT '0' COMMENT '更新时间',
    `create_by` bigint NOT NULL DEFAULT '0' COMMENT '创建者',
    `deleted_at` bigint NOT NULL DEFAULT '0' COMMENT '删除时间: 0=未删除',
    PRIMARY KEY (`id`),
    KEY `idx_bot_id` (`bot_id`),
    KEY `idx_company_id` (`company_id`),
    KEY `idx_wallet_type` (`wallet_type`),
    KEY `idx_deleted_at` (`deleted_at`)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='TG Bot 充值配置明细表';
