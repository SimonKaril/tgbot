package xbot

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-telegram/bot"
	"github.com/zeromicro/go-zero/core/logx"
)

// Bot 表示一个Telegram机器人
type Bot struct {
	token       string
	companyID   int64
	agentID     int64
	client      *bot.Bot
	running     bool
	mutex       sync.Mutex
	handlerFunc bot.HandlerFunc
	webhookUrl  string
}

// NewBot 创建一个新的Bot
func NewBot(companyID, agentID int64, token, webhookUrl string, handlerFunc bot.HandlerFunc, ctx context.Context) (*Bot, error) {

	client, err := bot.New(token)
	if err != nil {
		logx.WithContext(ctx).Errorf("NewBot failed to create telegram xbot: %v", err)
		return nil, err
	}

	return &Bot{
		token:       token,
		companyID:   companyID,
		agentID:     agentID,
		client:      client,
		handlerFunc: handlerFunc,
		running:     false,
		mutex:       sync.Mutex{},
		webhookUrl:  webhookUrl,
	}, nil
}

// Start 启动Bot
func (b *Bot) Start(ctx context.Context) error {

	logx.WithContext(ctx).Debugf("Starting xbot with token: %s", b.token)

	b.mutex.Lock()
	defer b.mutex.Unlock()

	if b.running {
		return nil
	}

	// 注册消息处理器
	b.client.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, b.handlerFunc)
	b.client.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, b.handlerFunc)
	// 注册回调查询处理器
	b.client.RegisterHandler(bot.HandlerTypeCallbackQueryData, "", bot.MatchTypePrefix, b.handlerFunc)

	// 启动Webhook
	if err := b.startWebhook(ctx); err != nil {
		logx.WithContext(ctx).Errorf("Start failed to start webhook: %v", err)
		return err
	}

	b.running = true
	return nil
}

// Stop 停止Bot
func (b *Bot) Stop(ctx context.Context) error {

	logx.WithContext(ctx).Debugf("Stopping xbot with token: %s", b.token)

	b.mutex.Lock()
	defer b.mutex.Unlock()

	if !b.running {
		return nil
	}

	// 删除Webhook
	reqCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	if _, err := b.client.DeleteWebhook(reqCtx, &bot.DeleteWebhookParams{}); err != nil {
		logx.WithContext(ctx).Errorf("Stop failed to delete webhook: %w", err)
		return err
	}

	b.running = false
	return nil
}

// startWebhook 启动Webhook
func (b *Bot) startWebhook(ctx context.Context) error {

	logx.WithContext(ctx).Debugf("Starting webhook for xbot with token: %s", b.token)

	reqCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()

	// 先删除现有的webhook
	_, err := b.client.DeleteWebhook(reqCtx, &bot.DeleteWebhookParams{
		DropPendingUpdates: false, // 不丢弃待处理的更新
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("startWebhook failed to delete webhook for xbot with token %s: %v", b.token, err)
		return err
	}

	webhookURL := fmt.Sprintf("%s/%s", b.webhookUrl, b.token)

	// 设置Webhook
	_, err = b.client.SetWebhook(reqCtx, &bot.SetWebhookParams{
		URL: webhookURL,
	})

	return err
}

// GetToken 获取Bot的Token
func (b *Bot) GetToken() string {
	return b.token
}

// GetCompanyID 获取Bot的公司ID
func (b *Bot) GetCompanyID() int64 {
	return b.companyID
}

func (b *Bot) GetAgentID() int64 {
	return b.agentID
}

// IsRunning 检查Bot是否正在运行
func (b *Bot) IsRunning() bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.running
}

func (b *Bot) GetClient() *bot.Bot {
	return b.client
}

func (b *Bot) SendMessage(ctx context.Context, chatID int64, message string) error {
	_, err := b.client.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   message,
	})
	return err
}
