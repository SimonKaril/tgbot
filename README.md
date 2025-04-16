## 项目概述
TG机器人游戏平台是一个基于Telegram Bot API构建的游戏服务系统，允许公司管理自己的Telegram机器人，提供会员互动能力。该系统支持多语言国际化，可连接到公司的业务系统，实现会员验证和游戏操作。


## 项目结构

```
tgbot-rpc/
├── internal             # 内部实现
│   ├── base             # 基础定义
│   ├── config           # 配置管理
│   ├── logic            # 业务逻辑
│   ├── model            # 数据模型
│   ├── rpcclient        # RPC客户端
│   ├── server           # 服务端实现
│   ├── sql              # SQL查询
│   ├── svc              # 服务容器
│   └── xbot             # 机器人相关实现
│       ├── bothandler   # 机器人消息处理器
│       ├── botmanager   # 机器人管理器
│       └── botmenu      # 机器人菜单
├── etc                  # 配置文件
│   └── lang             # 多语言配置
├── types                # 类型定义
└── tgBotClient          # 客户端库
```

## Telegram机器人游戏发布流程文档

### 1. 前期准备

#### 1.1 创建Telegram机器人
- 通过Telegram官方机器人 @BotFather 创建新机器人
- 按照提示设置机器人名称和用户名
- 获取并保存机器人Token
- 配置机器人基本信息（头像、描述等）

### 2. 后台配置流程

#### 2.1 添加机器人
- api请求"添加机器人"接口(/admin/tgbot/v1/add_bot)
  - botToken
  - companyId

#### 2.2 配置Webhook
- 系统将自动为每个机器人配置Webhook URL
- Webhook URL格式：`https://{gatway Url}/tgbot/v1/bot_callback/{机器人Token}`
- 可在etc/tgbot.yaml配置文件中修改Webhook基础URL

### 3. 启动服务
- 启动服务后服务自动绑定bot到Webhook URL
- bot返回消息会返回到Webhook URL
- gateway接收到信息转发到tgbot服务
- 根据业务进行处理

#### model 生成
```
  gentool -dsn "root:tRyf6U58C1EI@tcp(192.168.50.251:3306)/tg_bot?charset=utf8mb4&parseTime=true" -tables "tg_bot_tokens, tg_bot_menus, tg_bot_menu_contents, tg_bot_function_types"  -onlyModel
```
