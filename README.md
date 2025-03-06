# Telegram Bot RPC 服务

这是一个基于 Go-Zero 框架的 Telegram Bot RPC 服务，用于管理多个 Telegram 机器人。该服务提供了创建、更新和管理机器人的功能，并支持通过 Webhook 处理机器人消息。


## 项目结构

```
tgbot-rpc/
├── etc/ # 配置文件
├── internal/ # 内部代码
│ ├── botmanager/ # 机器人管理器
│ ├── config/ # 配置结构
│ ├── logic/ # 业务逻辑
│ ├── model/ # 数据模型
│ ├── server/ # RPC服务器
│ ├── svc/ # 服务上下文
│ └── types/ # 类型定义
├── tgbotclient/ # 客户端代码
├── tgbot.go # 主入口
└── tgbot.proto # 协议定义
```
