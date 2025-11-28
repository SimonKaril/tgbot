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

			b, newErr := xbot.NewBot(botToken.CompanyID, botToken.AgentID, botToken.BotToken, m.webhookUrl, m.botHandlerFunc, ctx)
			if newErr != nil {
				logx.WithContext(ctx).Errorf("LoadBot failed to create bot %s: %v", botToken.BotToken, err)
				continue
			}

			if botToken.Description != "" {
				// 设置机器人描述
				descriptionParams := &bot.SetMyDescriptionParams{
					Description: botToken.Description,
				}

				// 发送请求设置描述
				success, descErr := b.GetClient().SetMyDescription(ctx, descriptionParams)
				if descErr != nil {
					logx.WithContext(ctx).Errorf("LoadBot set bot desc err desc(%s) err(%v)", botToken.Description, err)
				} else if !success {
					logx.WithContext(ctx).Errorf("LoadBot set bot desc fail desc(%s)", botToken.Description)
				}
			}

			if startErr := b.Start(ctx); startErr != nil {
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
		logx.WithContext(ctx).Infof("GetName Bot with token %s not found in cache, creating temporary instance", token)
		// 如果缓存中没有，临时创建一个bot实例
		tgBot, err = xbot.NewBot(0, 0, token, "", nil, ctx) // 使用零值作为companyID，不需要webhook和handler
		if err != nil {
			logx.WithContext(ctx).Errorf("GetName failed to create temporary bot instance: %v", err)
			return "", nil
		}
	}

	botUser, err := tgBot.GetClient().GetMe(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetName failed to get bot user: %v", err)
		return "", err
	}
	return botUser.Username, nil
}

func (m *BotManager) CreateToken(ctx context.Context, companyID, agentId int64, token, des string) error {
	logx.WithContext(ctx).Debugf("CreateToken companyID: %d, token: %s", companyID, token)

	if token != "" {
		// 兜底防止有已存在的情况，已存在需停止
		oldBot, ok := m.GetBot(ctx, token)
		// 找到的话就需要停止
		if ok {
			err := oldBot.Stop(ctx)
			if err != nil {
				logx.WithContext(ctx).Errorf("CreateToken failed to stop bot: %v", err)
				return err
			}
		}

	} else {
		return errors.New("token is empty")
	}

	newBot, err := xbot.NewBot(companyID, agentId, token, m.webhookUrl, m.botHandlerFunc, ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("CreateToken failed to create bot %s: %v", token, err)
		return err
	}

	// 检查bot是否已绑定webhook，如果已绑定则删除
	webhookInfo, err := newBot.GetClient().GetWebhookInfo(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("CreateToken failed to get webhook info: %v", err)
		return err
	}
	// 如果webhook URL不为空，说明已经绑定了webhook
	if webhookInfo.URL != "" {
		logx.WithContext(ctx).Infof("CreateToken bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
		if _, err = newBot.GetClient().DeleteWebhook(ctx, &bot.DeleteWebhookParams{
			DropPendingUpdates: false, // 不丢弃待处理的更新
		}); err != nil {
			logx.WithContext(ctx).Errorf("CreateToken failed to delete existing webhook: %w", err)
			return err
		}
	}

	if des != "" {
		// 设置机器人描述
		descriptionParams := &bot.SetMyDescriptionParams{
			Description: des,
		}

		// 发送请求设置描述
		success, descErr := newBot.GetClient().SetMyDescription(ctx, descriptionParams)
		if descErr != nil {
			logx.WithContext(ctx).Errorf("CreateToken set bot desc err desc(%s) err(%v)", des, descErr)
		} else if !success {
			logx.WithContext(ctx).Errorf("CreateToken set bot desc fail desc(%s)", des)
		}
	}

	if err = newBot.Start(ctx); err != nil {
		logx.WithContext(ctx).Errorf("CreateToken failed to start bot %s: %v", token, err)
		return err
	}

	m.mutex.Lock()
	m.botMap[token] = newBot
	m.mutex.Unlock()
	return nil
}

func (m *BotManager) UpdateToken(ctx context.Context, companyID, agentId int64, oldToken, token, des string) error {
	logx.WithContext(ctx).Debugf("UpdateToken companyID: %d, token: %s, oldToken: %s", companyID, token, oldToken)

	if token != "" && oldToken != "" {
		// 已存在需停止(删除了之后oldToken会有空的情况)
		oldBot, ok := m.GetBot(ctx, oldToken)
		if !ok {
			return fmt.Errorf("UpdateToken failed to get bot token(%s)", oldToken)
		}

		err := oldBot.Stop(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("UpdateToken failed to stop bot: %v", err)
			return err
		}
	}

	newBot, err := xbot.NewBot(companyID, agentId, token, m.webhookUrl, m.botHandlerFunc, ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("UpdateToken failed to create bot %s: %v", token, err)
		return err
	}

	// 检查bot是否已绑定webhook，如果已绑定则删除
	webhookInfo, err := newBot.GetClient().GetWebhookInfo(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("UpdateToken failed to get webhook info: %v", err)
		return err
	}
	// 如果webhook URL不为空，说明已经绑定了webhook
	if webhookInfo.URL != "" {
		logx.WithContext(ctx).Infof("UpdateToken bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
		if _, err = newBot.GetClient().DeleteWebhook(ctx, &bot.DeleteWebhookParams{
			DropPendingUpdates: false, // 不丢弃待处理的更新
		}); err != nil {
			logx.WithContext(ctx).Errorf("UpdateToken failed to delete existing webhook: %w", err)
			return err
		}
	}

	if err = newBot.Start(ctx); err != nil {
		logx.WithContext(ctx).Errorf("UpdateToken failed to start bot %s: %v", token, err)
		return err
	}

	m.mutex.Lock()
	m.botMap[token] = newBot
	m.mutex.Unlock()
	return nil
}

// DeleteBot 根据token删除Bot，会停止Bot并从管理器中移除
func (m *BotManager) DeleteBot(ctx context.Context, token string) error {
	logx.WithContext(ctx).Debugf("DeleteToken token: %s", token)

	m.mutex.RLock()
	tgBot, ok := m.botMap[token]
	m.mutex.RUnlock()

	if !ok {
		return fmt.Errorf("DeleteToken failed to get bot token(%s)", token)
	}

	// 停止Bot
	if err := tgBot.Stop(ctx); err != nil {
		logx.WithContext(ctx).Errorf("DeleteToken failed to stop bot: %v", err)
		return err
	}

	// 从管理器中移除
	m.mutex.Lock()
	delete(m.botMap, token)
	m.mutex.Unlock()

	logx.WithContext(ctx).Infof("DeleteToken successfully removed bot with token: %s", token)
	return nil
}

// AddBot 添加单个Bot到管理器中
func (m *BotManager) AddBot(ctx context.Context, companyID, agentId int64, token string) error {
	logx.WithContext(ctx).Debugf("AddBot companyID: %d, token: %s", companyID, token)

	// 检查token是否已存在
	m.mutex.RLock()
	_, exists := m.botMap[token]
	m.mutex.RUnlock()

	if exists {
		// 如果已存在，直接返回即可
		logx.WithContext(ctx).Errorf("AddBot failed to add, existing bot token(%s), companyId(%d)", token, companyID)
		return nil
	}

	// 创建新的Bot实例
	b, err := xbot.NewBot(companyID, agentId, token, m.webhookUrl, m.botHandlerFunc, ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("AddBot failed to create bot: %v", err)
		return err
	}

	// 检查bot是否已绑定webhook，如果已绑定则删除
	webhookInfo, err := b.GetClient().GetWebhookInfo(ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("AddBot failed to get webhook info: %v", err)
		return err
	}

	// 如果webhook URL不为空且不是我们想要的URL，则删除
	if webhookInfo.URL != "" && webhookInfo.URL != m.webhookUrl {
		logx.WithContext(ctx).Infof("AddBot bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
		if _, err = b.GetClient().DeleteWebhook(ctx, &bot.DeleteWebhookParams{
			DropPendingUpdates: false,
		}); err != nil {
			logx.WithContext(ctx).Errorf("AddBot failed to delete existing webhook: %w", err)
			return err
		}
	}

	// 启动Bot
	if err = b.Start(ctx); err != nil {
		logx.WithContext(ctx).Errorf("AddBot failed to start bot: %v", err)
		return err
	}

	// 将Bot添加到管理器中
	m.mutex.Lock()
	m.botMap[token] = b
	m.mutex.Unlock()

	logx.WithContext(ctx).Infof("AddBot successfully added bot with token: %s", token)
	return nil
}

func (m *BotManager) UpdateDes(ctx context.Context, token, des string) error {
	logx.WithContext(ctx).Debugf("UpdateDes token: %s, des: %d", token, des)
	if token == "" {
		logx.WithContext(ctx).Errorf("UpdateDes token(%s) err!", token)
		return fmt.Errorf("UpdateDes token(%s) err", token)
	}

	exitBot, ok := m.GetBot(ctx, token)
	if !ok {
		return fmt.Errorf("UpdateDes failed to get bot token(%s)", token)
	}
	if des == "" {
		logx.WithContext(ctx).Infof("UpdateDes bot desc nil")
	}

	// 设置机器人描述
	descriptionParams := &bot.SetMyDescriptionParams{
		Description: des,
	}

	// 发送请求设置描述
	success, descErr := exitBot.GetClient().SetMyDescription(ctx, descriptionParams)
	if descErr != nil {
		logx.WithContext(ctx).Errorf("UpdateDes set bot desc err desc(%s) err(%v)", des, descErr)
		return descErr
	} else if !success {
		logx.WithContext(ctx).Errorf("UpdateDes set bot desc fail desc(%s)", des)
	}

	return nil
}
