package botmanager

import (
	"context"
	"fmt"
	"sync"
	"time"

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

		logx.Debugf("LoadBot botTokens: %v, offset: %d", botTokens, offset)

		if len(botTokens) == 0 {
			logx.Infof("LoadBot no more bot tokens to load")
			break
		}

		for _, botToken := range botTokens {

			b, err := xbot.NewBot(botToken.CompanyID, botToken.BotToken, m.webhookUrl, m.botHandlerFunc)
			if err != nil {
				logx.Errorf("LoadBot failed to create bot %s: %v", botToken.BotToken, err)
				continue
			}

			if err := b.Start(ctx); err != nil {
				logx.Errorf("LoadBot failed to start bot %s: %v", botToken.BotToken, err)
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

	logx.Debugf("CreateOrUpdateToken companyID: %d, token: %s", companyID, token)

	oldToken, err := m.botTokenModel.FindByCompanyID(ctx, companyID)
	if err != nil {
		logx.Errorf("CreateOrUpdateToken failed to find bot token: %v", err)
		return err
	}
	// todo: 老 token 是否先停掉？再更新后启动新 token

	oldToken.BotToken = token

	// todo 验证bot是否合法
	if err := m.botTokenModel.Update(ctx, oldToken); err != nil {
		logx.Errorf("CreateOrUpdateToken failed to update bot token: %v", err)
		return err
	}

	return nil
}

// UpdateBotStatus 更新Bot状态
func (m *BotManager) UpdateBotStatus(ctx context.Context, id int64, status int) error {

	logx.Debugf("UpdateBotStatus id: %d, status: %d", id, status)

	if token, err := m.botTokenModel.FindOne(ctx, id); err != nil || token == nil {
		logx.Errorf("UpdateBotStatus failed to find xbot token: %v", err)
		return err
	}

	if err := m.botTokenModel.UpdateStatus(ctx, id, status); err != nil {
		logx.Errorf("UpdateBotStatus failed to update xbot status: %v", err)
		return err
	}

	return nil
}
