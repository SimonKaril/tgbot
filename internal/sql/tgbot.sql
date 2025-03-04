CREATE TABLE `tg_bot_tokens`
(
    `id`               BIGINT AUTO_INCREMENT COMMENT 'id',
    `company_id`       BIGINT       DEFAULT 0                 NOT NULL COMMENT '公司 id',
    `bot_token`        VARCHAR(100) DEFAULT ''               NOT NULL COMMENT '公司 bot token',
    `status`           TINYINT      DEFAULT 1 NOT NULL COMMENT '状态: 1=启用 2=禁用',
    `created_at`       DATETIME     DEFAULT CURRENT_TIMESTAMP NOT NULL COMMENT '创建时间',
    `updated_at`       DATETIME     DEFAULT CURRENT_TIMESTAMP NOT NULL ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_company_id` (`company_id`)
) COMMENT '公司 tg bot token 表';
