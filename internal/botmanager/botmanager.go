package botmanager

import (
	"context"
	"fmt"
	"github.com/go-telegram/bot"
	"sync"

	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// BotManager 负责管理所有的Telegram Bot
type BotManager struct {
	botMap        map[string]*Bot
	botTokenModel model.BotTokenModel
	mutex         sync.RWMutex
	config        config.Config
	botHandler    bot.HandlerFunc
}

// NewBotManager 创建一个新的BotManager
func NewBotManager(botTokenModel model.BotTokenModel, config config.Config, botHandler bot.HandlerFunc) *BotManager {
	return &BotManager{
		botMap:        make(map[string]*Bot),
		botTokenModel: botTokenModel,
		mutex:         sync.RWMutex{},
		config:        config,
		botHandler:    botHandler,
	}
}

// LoadBot 程序启动时，加载所有状态开启的 bot, 会阻塞主进程
func (m *BotManager) LoadBot(ctx context.Context) error {

	pageSize := 100
	var offset int64 = 0

	for {
		botTokens, err := m.botTokenModel.FindAllEnabled(ctx, offset, pageSize)
		if err != nil {
			return fmt.Errorf("LoadBot failed to find enabled bot tokens: %w", err)
		}

		if len(botTokens) == 0 {
			break
		}

		for _, botToken := range botTokens {
			bot, err := NewBot(botToken.CompanyID, botToken.BotToken, m.config, m.botHandler)
			if err != nil {
				logx.Errorf("LoadBot failed to create bot %s: %v", botToken.BotToken, err)
				continue
			}

			if err := bot.Start(ctx); err != nil {
				logx.Errorf("LoadBot failed to start bot %s: %v", botToken.BotToken, err)
				continue
			}

			m.mutex.Lock()
			m.botMap[botToken.BotToken] = bot
			m.mutex.Unlock()
		}

		offset += int64(pageSize)
	}

	return nil
}

// GetBot 根据token获取Bot
func (m *BotManager) GetBot(ctx context.Context, token string) (*Bot, error) {

	m.mutex.RLock()
	defer m.mutex.RUnlock()

	bot, exists := m.botMap[token]
	if !exists {
		logx.Errorf("GetBot bot not found")
		return nil, fmt.Errorf("GetBot bot not found")
	}
	return bot, nil
}

// CreateOrUpdateToken 创建或更新 Bot Token
// 先处理内存，再处理数据库
// 内存如果已存在则重启
// 内存如果不存在则启动
// 数据库如果已存在则更新
// 数据库如果不存在则创建
func (m *BotManager) CreateOrUpdateToken(ctx context.Context, companyID int64, token string) error {
	oldToken, err := m.botTokenModel.FindByCompanyID(ctx, companyID)
	if err != nil {
		logx.Errorf("CreateOrUpdateToken failed to find bot token: %v", err)
		return err
	}

	oldToken.BotToken = token
	// todo 验证bot是否合法
	err = m.botTokenModel.Update(ctx, oldToken)
	if err != nil {
		logx.Errorf("CreateOrUpdateToken failed to update bot token: %v", err)
		return err
	}

	return nil
}

// UpdateBotStatus 更新Bot状态
func (m *BotManager) UpdateBotStatus(ctx context.Context, id int64, status int) error {
	botToken, err := m.botTokenModel.FindOne(ctx, id)
	if err != nil || botToken == nil {
		logx.Errorf("UpdateBotStatus failed to find bot token: %v", err)
		return err
	}
	err = m.botTokenModel.UpdateStatus(ctx, id, status)
	if err != nil {
		logx.Errorf("UpdateBotStatus failed to update bot status: %v", err)
		return err
	}

	return nil
}

// GetBotMap 获取所有Bot的映射表
func (m *BotManager) GetBotMap() map[string]*Bot {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// 创建一个botMap的副本
	botMapCopy := make(map[string]*Bot, len(m.botMap))
	for token, bot := range m.botMap {
		botMapCopy[token] = bot
	}

	return botMapCopy
}
