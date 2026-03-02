-- 推送额外信息表：
DROP TABLE if EXISTS `tg_bot_push_extra`;
CREATE TABLE `tg_bot_push_extra`
(
    `id`         BIGINT AUTO_INCREMENT COMMENT 'id',
    `bot_id`        BIGINT DEFAULT 0   NOT NULL COMMENT 'bot id',
    `receiver_type`    TINYINT      DEFAULT 1  NOT NULL COMMENT '接收者类型: 1=tg账号 2=tg群组',
    `receiver_ids` JSON         DEFAULT (json_array()) NULL COMMENT '接收者列表',
    `content_type`    TINYINT      DEFAULT 1  NOT NULL COMMENT '内容类型: 1=文本 2=图片 3=视频 4=语音 5=文件',
    `push_content` JSON         DEFAULT (json_array()) NULL COMMENT '推送内容',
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
    `status` TINYINT      DEFAULT 1  NOT NULL COMMENT '状态: 1=启用 2=禁用',
    `title_sort_order` int NOT NULL DEFAULT 0 COMMENT '标题排序',
    `created_at` bigint NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` bigint NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`)
) COMMENT '电报机器人推送内容表';

ALTER TABLE tg_bot_tokens
MODIFY COLUMN description VARCHAR(1000) NOT NULL DEFAULT '' COMMENT 'tgBot描述';

insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','当日输赢', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日输赢', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','当日充提差', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日充提差', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','当日充值总额', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日充值总额', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','今日首存金额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日首存金额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','今日二存金额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日二存金额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','今日三存金额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日三存金额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','当日提款值总额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日提款值总额/人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','当日活动彩金', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (1, 'C端运营数据','昨日活动彩金', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (2, '财务数据','今日三方存款', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (2, '财务数据','昨日三方存款', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (2, '财务数据','今日自营存款', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (2, '财务数据','昨日自营存款', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (2, '财务数据','今日公司存款', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (2, '财务数据','昨日公司存款', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','今日投注人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','昨日投注人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','今日有效投注', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','昨日有效投注', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','今日会员返水金额', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','昨日会员返水金额', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','今日代理返水金额', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (3, '投注数据','昨日代理返水金额', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','今日登录人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','昨日登录人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','今日在线最大人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','昨日在线最大人数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','今日注册数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','昨日注册数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','今日绑定手机数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','昨日绑定手机数', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','安卓今日注册', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','安卓昨日注册', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','ios今日注册', 1);
insert into tg_bot_push_contents (category, category_name, title, status) values (4, '注册登录数据','ios昨日注册', 1);

alter table tg_bot_menus add column bot_id bigint not null default 0 comment '机器人ID';
UPDATE tg_bot_menus m
JOIN tg_bot_tokens b
  ON m.company_id = b.company_id
 AND m.agent_id = b.agent_id
SET m.bot_id = b.id
WHERE m.bot_id = 0;
