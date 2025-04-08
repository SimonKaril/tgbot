package botmanager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"

	"git.168tzi.com/cash/tgbot/internal/model"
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
	botTokenModel  model.BotTokenModel
	mutex          sync.RWMutex
	botHandlerFunc bot.HandlerFunc
	webhookUrl     string
}

// NewBotManager 创建一个新的BotManager
func NewBotManager(botTokenModel model.BotTokenModel, webhookUrl string) *BotManager {
	return &BotManager{
		botMap:        make(map[string]*xbot.Bot),
		botTokenModel: botTokenModel,
		mutex:         sync.RWMutex{},
		webhookUrl:    webhookUrl,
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

		botTokens, err := m.botTokenModel.FindAllEnabled(ctx, offset, pageSize)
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

func (m *BotManager) CreateOrUpdateToken(ctx context.Context, companyID int64, token string) error {
	logx.WithContext(ctx).Debugf("CreateOrUpdateToken companyID: %d, token: %s", companyID, token)

	oldToken, err := m.botTokenModel.FindByCompanyID(ctx, companyID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to find bot token: %v", err)
		return err
	}
	if oldToken.BotToken != "" {
		// 已存在需停止
		oldBot, ok := m.GetBot(ctx, oldToken.BotToken)
		if !ok {
			return fmt.Errorf("CreateOrUpdateToken failed to get bot: %v", err)
		}

		err = oldBot.Stop(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to stop bot: %v", err)
			return err
		}
	}

	// todo 验证bot是否合法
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

		//logx.WithContext(ctx).Infof("CreateOrUpdateToken bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
		//
		//deleteCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		//defer cancel()
		//
		//// 尝试删除webhook，但如果失败则不阻止后续操作
		//_, deleteErr := newBot.GetClient().DeleteWebhook(deleteCtx, &bot.DeleteWebhookParams{})
		//if deleteErr != nil {
		//	// 只记录错误但不返回，允许继续执行
		//	logx.WithContext(ctx).Infof("CreateOrUpdateToken failed to delete webhook, but continuing: %v", deleteErr)
		//}
	}

	if err = newBot.Start(ctx); err != nil {
		logx.WithContext(ctx).Errorf("LoadBot failed to start bot %s: %v", token, err)
		return err
	}

	m.mutex.Lock()
	m.botMap[token] = newBot
	m.mutex.Unlock()

	oldToken.BotToken = token
	oldToken.CompanyID = companyID

	if err = m.botTokenModel.Update(ctx, oldToken); err != nil {
		logx.WithContext(ctx).Errorf("CreateOrUpdateToken failed to update bot token: %v", err)
		return err
	}

	return nil
}

// UpdateBotStatus 更新Bot状态
func (m *BotManager) UpdateBotStatus(ctx context.Context, token string, status int) error {

	logx.WithContext(ctx).Debugf("UpdateBotStatus token: %v, status: %d", token, status)

	tokenInfo, err := m.botTokenModel.FindByToken(ctx, token)
	if err != nil || tokenInfo == nil {
		logx.WithContext(ctx).Errorf("UpdateBotStatus failed to find xbot token: %v", err)
		return err
	}

	if err = m.botTokenModel.UpdateStatus(ctx, tokenInfo.ID, status); err != nil {
		logx.WithContext(ctx).Errorf("UpdateBotStatus failed to update xbot status: %v", err)
		return err
	}

	return nil
}
