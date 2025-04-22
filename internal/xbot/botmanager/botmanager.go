package botmanager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"git.168tzi.com/cash/tgbot/internal/dao/db"

	"git.168tzi.com/cash/tgbot/internal/xbot"
	"github.com/go-telegram/bot"
	"github.com/zeromicro/go-zero/core/logx"
)

// BotGetter for get bot
type BotGetter interface {
	GetBot(ctx context.Context, token string) (*xbot.Bot, bool)
}

//

// BotManager 负责管理所有的Telegram Bot
type BotManager struct {
	botMap         map[string]*xbot.Bot
	dBOperator     *db.DBOperator
	mutex          sync.RWMutex
	botHandlerFunc bot.HandlerFunc
	webhookUrl     string
}

// NewBotManager 创建一个新的BotManager
func NewBotManager(dBOperator *db.DBOperator, webhookUrl string) *BotManager {
	return &BotManager{
		botMap:     make(map[string]*xbot.Bot),
		dBOperator: dBOperator,
		mutex:      sync.RWMutex{},
		webhookUrl: webhookUrl,
	}
}

func (m *BotManager) SetBotHandlerFunc(botHandlerFunc bot.HandlerFunc) {
	m.botHandlerFunc = botHandlerFunc
}

// LoadBot 程序启动时，加载所有状态开启的 xbot, 会阻塞主进程
func (m *BotManager) LoadBot(ctx context.Context) error {
	var (
		pageSize = 100
		offset   = int64(0)
	)

	for {
		botTokens, err := m.dBOperator.TgBotTokensDao.FindAllEnabled(ctx, offset, pageSize)
		if err != nil {
			return fmt.Errorf("LoadBot failed to find enabled bot tokens: %w", err)
		}

		logx.WithContext(ctx).Debugf("LoadBot botTokens: %v, offset: %d", botTokens, offset)

		if len(botTokens) == 0 {
			logx.WithContext(ctx).Infof("LoadBot no more bot tokens to load")
			break
		}

		for _, botToken := range botTokens {

			b, err := xbot.NewBot(botToken.CompanyID, botToken.BotToken, m.webhookUrl, m.botHandlerFunc, ctx)
			if err != nil {
				logx.WithContext(ctx).Errorf("LoadBot failed to create bot %s: %v", botToken.BotToken, err)
				continue
			}

			if err := b.Start(ctx); err != nil {
				logx.WithContext(ctx).Errorf("LoadBot failed to start bot %s: %v", botToken.BotToken, err)
				continue
			}

			m.mutex.Lock()
			m.botMap[botToken.BotToken] = b
			m.mutex.Unlock()
		}

		offset += int64(pageSize)

		time.Sleep(time.Millisecond * 10) // release cpu
	}

	return nil
}

// GetBot 根据token获取Bot
func (m *BotManager) GetBot(ctx context.Context, token string) (*xbot.Bot, bool) {

	m.mutex.RLock()
	defer m.mutex.RUnlock()

	b, ok := m.botMap[token]
	return b, ok
}

func (m *BotManager) GetName(ctx context.Context, token string) (string, error) {
	var (
		tgBot *xbot.Bot
		ok    bool
		err   error
	)

	// 先尝试从缓存中获取
	tgBot, ok = m.GetBot(ctx, token)
	if !ok {
		logx.WithContext(ctx).Infof("Bot with token %s not found in cache, creating temporary instance", token)
		// 如果缓存中没有，临时创建一个bot实例
		tgBot, err = xbot.NewBot(0, token, "", nil, ctx) // 使用零值作为companyID，不需要webhook和handler
		if err != nil {
			logx.WithContext(ctx).Errorf("GetName failed to create temporary bot instance: %v", err)
			return "", fmt.Errorf("GetName failed to create temporary bot: %w", err)
		}
	}

	botUser, err := tgBot.GetClient().GetMe(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetName failed to get bot user: %v", err)
		return "", err
	}
	return botUser.Username, nil
}

func (m *BotManager) CreateToken(ctx context.Context, companyID int64, token string) error {
	logx.WithContext(ctx).Debugf("CreateOrUpdateToken companyID: %d, token: %s", companyID, token)

	if token != "" {
		// 兜底防止有已存在的情况，已存在需停止
		oldBot, ok := m.GetBot(ctx, token)
		if !ok {
			return fmt.Errorf("CreateOrUpdateToken failed to get bot token(%s)", token)
		}

		err := oldBot.Stop(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to stop bot: %v", err)
			return err
		}
	} else {
		return errors.New("token is empty")
	}

	newBot, err := xbot.NewBot(companyID, token, m.webhookUrl, m.botHandlerFunc, ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("LoadBot failed to create bot %s: %v", token, err)
		return err
	}

	// 检查bot是否已绑定webhook，如果已绑定则删除
	webhookInfo, err := newBot.GetClient().GetWebhookInfo(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to get webhook info: %v", err)
		return err
	}
	// 如果webhook URL不为空，说明已经绑定了webhook
	if webhookInfo.URL != "" {
		logx.WithContext(ctx).Infof("CreateOrUpdateToken bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
		if _, err = newBot.GetClient().DeleteWebhook(ctx, &bot.DeleteWebhookParams{
			DropPendingUpdates: false, // 不丢弃待处理的更新
		}); err != nil {
			logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to delete existing webhook: %w", err)
			return err
		}
	}

	if err = newBot.Start(ctx); err != nil {
		logx.WithContext(ctx).Errorf("LoadBot failed to start bot %s: %v", token, err)
		return err
	}

	m.mutex.Lock()
	m.botMap[token] = newBot
	m.mutex.Unlock()
	return nil
}

func (m *BotManager) UpdateToken(ctx context.Context, companyID int64, oldToken, token string) error {
	logx.WithContext(ctx).Debugf("CreateOrUpdateToken companyID: %d, token: %s, oldToken: %s", companyID, token, oldToken)

	if token != "" {
		// 已存在需停止
		oldBot, ok := m.GetBot(ctx, oldToken)
		if !ok {
			return fmt.Errorf("CreateOrUpdateToken failed to get bot token(%s)", oldToken)
		}

		err := oldBot.Stop(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to stop bot: %v", err)
			return err
		}
	}

	newBot, err := xbot.NewBot(companyID, token, m.webhookUrl, m.botHandlerFunc, ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("LoadBot failed to create bot %s: %v", token, err)
		return err
	}

	// 检查bot是否已绑定webhook，如果已绑定则删除
	webhookInfo, err := newBot.GetClient().GetWebhookInfo(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to get webhook info: %v", err)
		return err
	}
	// 如果webhook URL不为空，说明已经绑定了webhook
	if webhookInfo.URL != "" {
		logx.WithContext(ctx).Infof("CreateOrUpdateToken bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
		if _, err = newBot.GetClient().DeleteWebhook(ctx, &bot.DeleteWebhookParams{
			DropPendingUpdates: false, // 不丢弃待处理的更新
		}); err != nil {
			logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to delete existing webhook: %w", err)
			return err
		}
	}

	if err = newBot.Start(ctx); err != nil {
		logx.WithContext(ctx).Errorf("LoadBot failed to start bot %s: %v", token, err)
		return err
	}

	m.mutex.Lock()
	m.botMap[token] = newBot
	m.mutex.Unlock()

	return nil
}
