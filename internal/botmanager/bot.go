package botmanager

import (
	"context"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"
	"github.com/zeromicro/go-zero/core/logx"
	"sync"

	"github.com/go-telegram/bot"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// Bot 表示一个Telegram机器人
type Bot struct {
	token     string
	companyID int64
	client    *bot.Bot
	handler   *BotHandler
	running   bool
	mutex     sync.Mutex
	config    config.Config
}

// NewBot 创建一个新的Bot
func NewBot(companyID int64, token string, redisClient *redis.Redis, botTokenModel model.BotTokenModel, config config.Config) (*Bot, error) {

	client, err := bot.New(token)
	if err != nil {
		logx.Errorf("NewBot failed to create telegram bot: %v", err)
		return nil, err
	}

	handler := NewBotHandler(token, redisClient, botTokenModel, config)

	return &Bot{
		token:     token,
		companyID: companyID,
		client:    client,
		handler:   handler,
		running:   false,
		mutex:     sync.Mutex{},
		config:    config,
	}, nil
}

// Start 启动Bot
func (b *Bot) Start(ctx context.Context) error {

	b.mutex.Lock()
	defer b.mutex.Unlock()

	if b.running {
		return nil
	}

	// 注册消息处理器
	b.client.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, b.handler.HandleStart)
	b.client.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, b.handler.HandleDefault)

	// 启动Webhook
	if err := b.startWebhook(ctx); err != nil {
		logx.Errorf("Start failed to start webhook: %v", err)
		return err
	}

	b.running = true
	return nil
}

// Stop 停止Bot
func (b *Bot) Stop(ctx context.Context) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if !b.running {
		return nil
	}

	// 删除Webhook
	if _, err := b.client.DeleteWebhook(ctx, &bot.DeleteWebhookParams{}); err != nil {
		logx.Errorf("Stop failed to delete webhook: %w", err)
		return err
	}

	b.running = false
	return nil
}

// startWebhook 启动Webhook
func (b *Bot) startWebhook(ctx context.Context) error {
	// 先删除现有的webhook
	_, err := b.client.DeleteWebhook(context.Background(), &bot.DeleteWebhookParams{
		DropPendingUpdates: false, // 不丢弃待处理的更新
	})
	if err != nil {
		logx.Errorf("startWebhook failed to delete webhook for bot with token %s: %v", b.token, err)
		return err
	}

	// 这里应该从配置中获取webhook URL, TODO: 从配置中获取 webhook URL
	webhookURL := b.config.Webhook.Domain + "/" + b.token

	// 设置Webhook
	_, err = b.client.SetWebhook(ctx, &bot.SetWebhookParams{
		URL: webhookURL,
	})

	if err != nil {
		logx.Errorf("failed to set webhook: %w", err)
		return err
	}

	return nil
}

// GetToken 获取Bot的Token
func (b *Bot) GetToken() string {
	return b.token
}

// GetCompanyID 获取Bot的公司ID
func (b *Bot) GetCompanyID() int64 {
	return b.companyID
}

// IsRunning 检查Bot是否正在运行
func (b *Bot) IsRunning() bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.running
}
