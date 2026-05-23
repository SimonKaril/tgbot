package botmanager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/db"
	"git.168tzi.com/cash/tgbot/internal/xbot"
	"github.com/go-telegram/bot"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	// Redis key pattern for bot info
	botInfoKeyPattern = "cash:tgbot:bot_info:%s" // %s = token
	// Redis key for all bot tokens set
	botTokensSetKey = "cash:tgbot:bot_tokens"
	// Redis lock key pattern
	botLockKeyPattern = "cash:tgbot:lock:%s" // %s = token
	// 锁过期时间
	lockExpireSeconds = 10
)

// botInfo 存储在 Redis 中的 Bot 元数据
type botInfo struct {
	Token       string `json:"token"`
	CompanyID   int64  `json:"company_id"`
	AgentID     int64  `json:"agent_id"`
	Description string `json:"description"`
	Running     bool   `json:"running"`
}

// BotGetter for get bot
type BotGetter interface {
	GetBot(ctx context.Context, token string) (*xbot.Bot, bool)
}

// BotManager 负责管理所有的Telegram Bot
// 使用 Redis 存储 Bot 元数据，sync.Map 作为本地缓存
type BotManager struct {
	botCache       sync.Map // 本地缓存 token -> *xbot.Bot
	dBOperator     *db.DBOperator
	redisCli       *redis.Redis
	botHandlerFunc bot.HandlerFunc
	webhookUrl     string
}

// NewBotManager 创建一个新的BotManager
func NewBotManager(dBOperator *db.DBOperator, webhookUrl string, redisCli *redis.Redis) *BotManager {
	return &BotManager{
		dBOperator: dBOperator,
		redisCli:   redisCli,
		webhookUrl: webhookUrl,
	}
}

func (m *BotManager) SetBotHandlerFunc(botHandlerFunc bot.HandlerFunc) {
	m.botHandlerFunc = botHandlerFunc
}

// getBotInfoKey 获取 bot info 的 Redis key
func (m *BotManager) getBotInfoKey(token string) string {
	return fmt.Sprintf(botInfoKeyPattern, token)
}

// getBotLockKey 获取 bot lock 的 Redis key
func (m *BotManager) getBotLockKey(token string) string {
	return fmt.Sprintf(botLockKeyPattern, token)
}

// acquireLock 获取分布式锁
func (m *BotManager) acquireLock(ctx context.Context, token string) (bool, error) {
	lockKey := m.getBotLockKey(token)
	ok, err := m.redisCli.SetnxExCtx(ctx, lockKey, "1", lockExpireSeconds)
	if err != nil {
		return false, fmt.Errorf("acquire lock failed: %w", err)
	}
	return ok, nil
}

// releaseLock 释放分布式锁
func (m *BotManager) releaseLock(ctx context.Context, token string) error {
	lockKey := m.getBotLockKey(token)
	_, err := m.redisCli.DelCtx(ctx, lockKey)
	if err != nil {
		return fmt.Errorf("release lock failed: %w", err)
	}
	return nil
}

// withLock 带锁执行操作
func (m *BotManager) withLock(ctx context.Context, token string, fn func() error) error {
	// 尝试获取锁，最多重试 10 次
	var acquired bool
	var err error
	for i := 0; i < 10; i++ {
		acquired, err = m.acquireLock(ctx, token)
		if err != nil {
			return err
		}
		if acquired {
			break
		}
		time.Sleep(time.Millisecond * 100)
	}

	if !acquired {
		return fmt.Errorf("failed to acquire lock for token %s after retries", base.MaskToken(token))
	}

	defer func() {
		if relErr := m.releaseLock(ctx, token); relErr != nil {
			logx.WithContext(ctx).Errorf("withLock release lock failed: %v", relErr)
		}
	}()

	return fn()
}

// setBotInfo 保存 Bot 信息到 Redis
func (m *BotManager) setBotInfo(ctx context.Context, info *botInfo) error {
	data, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("marshal bot info failed: %w", err)
	}

	key := m.getBotInfoKey(info.Token)
	if err = m.redisCli.SetCtx(ctx, key, string(data)); err != nil {
		return fmt.Errorf("set bot info to redis failed: %w", err)
	}

	// 将 token 添加到 set 中
	if _, err = m.redisCli.SaddCtx(ctx, botTokensSetKey, info.Token); err != nil {
		return fmt.Errorf("add token to set failed: %w", err)
	}

	return nil
}

// getBotInfo 从 Redis 获取 Bot 信息，如果 Redis 没有则从数据库查找
func (m *BotManager) getBotInfo(ctx context.Context, token string) (*botInfo, error) {
	key := m.getBotInfoKey(token)
	data, err := m.redisCli.GetCtx(ctx, key)
	if err != nil {
		logx.WithContext(ctx).Errorf("getBotInfo failed to get from redis: %v", err)
		// Redis 获取失败，尝试从数据库查找
		return m.getBotInfoFromDB(ctx, token)
	}

	if data == "" {
		// Redis 中没有数据（可能过期了），尝试从数据库查找
		return m.getBotInfoFromDB(ctx, token)
	}

	var info botInfo
	if err := json.Unmarshal([]byte(data), &info); err != nil {
		return nil, fmt.Errorf("unmarshal bot info failed: %w", err)
	}

	return &info, nil
}

// getBotInfoFromDB 从数据库获取 Bot 信息并同步到 Redis
func (m *BotManager) getBotInfoFromDB(ctx context.Context, token string) (*botInfo, error) {
	botToken, err := m.dBOperator.TgBotTokensDao.FindByToken(ctx, token)
	if err != nil {
		// 记录不存在是正常情况（比如新增 bot 时），不需要打印错误日志
		logx.WithContext(ctx).Errorf("getBotInfoFromDB token not found in db: %s", base.MaskToken(token))
		return nil, nil // 数据库也没有，返回 nil
	}

	if botToken == nil || botToken.BotToken == "" {
		return nil, nil
	}

	// 构建 botInfo
	info := &botInfo{
		Token:       botToken.BotToken,
		CompanyID:   botToken.CompanyID,
		AgentID:     botToken.AgentID,
		Description: botToken.Description,
		Running:     botToken.Status == 1, // status=1 表示启用
	}

	// 同步到 Redis
	if setErr := m.setBotInfo(ctx, info); setErr != nil {
		logx.WithContext(ctx).Errorf("getBotInfoFromDB failed to sync to redis: %v", setErr)
	}

	return info, nil
}

// deleteBotInfo 从 Redis 删除 Bot 信息
func (m *BotManager) deleteBotInfo(ctx context.Context, token string) error {
	key := m.getBotInfoKey(token)
	if _, err := m.redisCli.DelCtx(ctx, key); err != nil {
		return fmt.Errorf("delete bot info from redis failed: %w", err)
	}

	// 从 set 中移除 token
	if _, err := m.redisCli.SremCtx(ctx, botTokensSetKey, token); err != nil {
		return fmt.Errorf("remove token from set failed: %w", err)
	}

	return nil
}

// existsBotInfo 检查 Bot 信息是否存在
func (m *BotManager) existsBotInfo(ctx context.Context, token string) (bool, error) {
	key := m.getBotInfoKey(token)
	exists, err := m.redisCli.ExistsCtx(ctx, key)
	if err != nil {
		return false, fmt.Errorf("check bot info exists failed: %w", err)
	}
	return exists, nil
}

// createBotFromInfo 根据 botInfo 创建并启动 Bot 实例
func (m *BotManager) createBotFromInfo(ctx context.Context, info *botInfo) (*xbot.Bot, error) {
	b, err := xbot.NewBot(info.CompanyID, info.AgentID, info.Token, m.webhookUrl, m.botHandlerFunc, ctx)
	if err != nil {
		return nil, err
	}

	if info.Running {
		if err := b.Start(ctx); err != nil {
			return nil, err
		}
	}

	return b, nil
}

// setLocalCache 设置本地缓存
func (m *BotManager) setLocalCache(token string, b *xbot.Bot) {
	m.botCache.Store(token, b)
}

// getLocalCache 获取本地缓存
func (m *BotManager) getLocalCache(token string) (*xbot.Bot, bool) {
	if v, ok := m.botCache.Load(token); ok {
		return v.(*xbot.Bot), true
	}
	return nil, false
}

// deleteLocalCache 删除本地缓存
func (m *BotManager) deleteLocalCache(token string) {
	m.botCache.Delete(token)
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
			token := botToken.BotToken

			err = m.withLock(ctx, token, func() error {
				info := &botInfo{
					Token:       token,
					CompanyID:   botToken.CompanyID,
					AgentID:     botToken.AgentID,
					Description: botToken.Description,
					Running:     false, // 默认 false，启动成功后设置为 true
				}

				b, newErr := xbot.NewBot(botToken.CompanyID, botToken.AgentID, token, m.webhookUrl, m.botHandlerFunc, ctx)
				if newErr != nil {
					logx.WithContext(ctx).Errorf("LoadBot failed to create bot %s: %v", base.MaskToken(token), newErr)
					// 创建失败也保存到 Redis，Running 为 false
					if setErr := m.setBotInfo(ctx, info); setErr != nil {
						logx.WithContext(ctx).Errorf("LoadBot failed to save bot info to redis: %v", setErr)
					}
					return nil // 继续处理下一个
				}

				if botToken.Description != "" {
					descriptionParams := &bot.SetMyDescriptionParams{
						Description: botToken.Description,
					}
					success, descErr := b.GetClient().SetMyDescription(ctx, descriptionParams)
					if descErr != nil {
						logx.WithContext(ctx).Errorf("LoadBot set bot desc err desc(%s) err(%v)", botToken.Description, descErr)
					} else if !success {
						logx.WithContext(ctx).Errorf("LoadBot set bot desc fail desc(%s)", botToken.Description)
					}
				}

				if startErr := b.Start(ctx); startErr != nil {
					logx.WithContext(ctx).Errorf("LoadBot failed to start bot %s: %v", base.MaskToken(token), startErr)
					// 启动失败也保存到 Redis，Running 为 false
					if setErr := m.setBotInfo(ctx, info); setErr != nil {
						logx.WithContext(ctx).Errorf("LoadBot failed to save bot info to redis: %v", setErr)
					}
					return nil // 继续处理下一个
				}

				// 启动成功，设置 Running 为 true
				info.Running = true
				if setErr := m.setBotInfo(ctx, info); setErr != nil {
					logx.WithContext(ctx).Errorf("LoadBot failed to save bot info to redis: %v", setErr)
				}

				// 保存到本地缓存
				m.setLocalCache(token, b)

				return nil
			})

			if err != nil {
				logx.WithContext(ctx).Errorf("LoadBot withLock failed for token %s: %v", base.MaskToken(token), err)
			}
		}

		offset += int64(pageSize)

		time.Sleep(time.Millisecond * 10) // release cpu
	}

	return nil
}

// GetBot 根据token获取Bot
// 优先从本地缓存获取，没有则从 Redis 获取元数据并创建实例
func (m *BotManager) GetBot(ctx context.Context, token string) (*xbot.Bot, bool) {
	// 先从本地缓存获取
	if b, ok := m.getLocalCache(token); ok {
		return b, true
	}

	// 本地缓存没有，从 Redis 获取
	info, err := m.getBotInfo(ctx, token)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetBot failed to get bot info from redis: %v", err)
		return nil, false
	}

	if info == nil || !info.Running {
		return nil, false
	}

	// 从 Redis 获取到元数据，创建实例
	b, err := m.createBotFromInfo(ctx, info)
	if err != nil {
		logx.WithContext(ctx).Errorf("GetBot failed to create bot from redis info: %v", err)
		return nil, false
	}

	// 保存到本地缓存
	m.setLocalCache(token, b)

	return b, true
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
		logx.WithContext(ctx).Infof("GetName Bot with token %s not found in cache, creating temporary instance", base.MaskToken(token))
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
	logx.WithContext(ctx).Debugf("CreateToken companyID: %d, token: %s", companyID, base.MaskToken(token))

	if token == "" {
		return errors.New("token is empty")
	}

	return m.withLock(ctx, token, func() error {
		// 兜底防止有已存在的情况，已存在需停止
		// 先检查本地缓存
		if oldBot, ok := m.getLocalCache(token); ok {
			if stopErr := oldBot.Stop(ctx); stopErr != nil {
				logx.WithContext(ctx).Errorf("CreateToken failed to stop bot from cache: %v", stopErr)
				return stopErr
			}
			m.deleteLocalCache(token)
		} else {
			// 本地没有，检查 Redis
			info, _ := m.getBotInfo(ctx, token)
			if info != nil && info.Running {
				oldBot, err := m.createBotFromInfo(ctx, info)
				if err == nil {
					if stopErr := oldBot.Stop(ctx); stopErr != nil {
						logx.WithContext(ctx).Errorf("CreateToken failed to stop bot: %v", stopErr)
						return stopErr
					}
				}
			}
		}

		newBot, err := xbot.NewBot(companyID, agentId, token, m.webhookUrl, m.botHandlerFunc, ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("CreateToken failed to create bot %s: %v", base.MaskToken(token), err)
			return err
		}

		// 检查bot是否已绑定webhook，如果已绑定则删除
		webhookInfo, err := newBot.GetClient().GetWebhookInfo(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("CreateToken failed to get webhook info: %v", err)
			return err
		}
		if webhookInfo.URL != "" {
			logx.WithContext(ctx).Infof("CreateToken bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
			if _, err = newBot.GetClient().DeleteWebhook(ctx, &bot.DeleteWebhookParams{
				DropPendingUpdates: false,
			}); err != nil {
				logx.WithContext(ctx).Errorf("CreateToken failed to delete existing webhook: %v", err)
				return err
			}
		}

		if des != "" {
			descriptionParams := &bot.SetMyDescriptionParams{
				Description: des,
			}
			success, descErr := newBot.GetClient().SetMyDescription(ctx, descriptionParams)
			if descErr != nil {
				logx.WithContext(ctx).Errorf("CreateToken set bot desc err desc(%s) err(%v)", des, descErr)
			} else if !success {
				logx.WithContext(ctx).Errorf("CreateToken set bot desc fail desc(%s)", des)
			}
		}

		if err = newBot.Start(ctx); err != nil {
			logx.WithContext(ctx).Errorf("CreateToken failed to start bot %s: %v", base.MaskToken(token), err)
			return err
		}

		// 保存到 Redis
		newInfo := &botInfo{
			Token:       token,
			CompanyID:   companyID,
			AgentID:     agentId,
			Description: des,
			Running:     true,
		}
		if err := m.setBotInfo(ctx, newInfo); err != nil {
			logx.WithContext(ctx).Errorf("CreateToken failed to save bot info to redis: %v", err)
		}

		// 保存到本地缓存
		m.setLocalCache(token, newBot)

		return nil
	})
}

func (m *BotManager) UpdateToken(ctx context.Context, companyID, agentId int64, oldToken, token, des string) error {
	logx.WithContext(ctx).Debugf("UpdateToken companyID: %d, agentId: %d, token: %s, oldToken: %s", companyID, agentId, base.MaskToken(token), base.MaskToken(oldToken))

	// 如果 oldToken 和 token 不同，需要对两个 token 都加锁
	if oldToken != "" && oldToken != token {
		// 先处理旧 token
		err := m.withLock(ctx, oldToken, func() error {
			// 先检查本地缓存
			if oldBot, ok := m.getLocalCache(oldToken); ok {
				if stopErr := oldBot.Stop(ctx); stopErr != nil {
					logx.WithContext(ctx).Errorf("UpdateToken failed to stop bot from cache: %v", stopErr)
					return stopErr
				}
				m.deleteLocalCache(oldToken)
			} else {
				// 本地没有，检查 Redis
				oldInfo, _ := m.getBotInfo(ctx, oldToken)
				if oldInfo == nil {
					return fmt.Errorf("UpdateToken failed to get bot token(%s)", base.MaskToken(oldToken))
				}

				if oldInfo.Running {
					oldBot, err := m.createBotFromInfo(ctx, oldInfo)
					if err != nil {
						return fmt.Errorf("UpdateToken failed to create old bot: %w", err)
					}

					if stopErr := oldBot.Stop(ctx); stopErr != nil {
						logx.WithContext(ctx).Errorf("UpdateToken failed to stop bot: %v", stopErr)
						return stopErr
					}
				}
			}

			// 删除旧的 Redis 记录
			if delErr := m.deleteBotInfo(ctx, oldToken); delErr != nil {
				logx.WithContext(ctx).Errorf("UpdateToken failed to delete old bot info from redis: %v", delErr)
			}

			return nil
		})

		if err != nil {
			return err
		}
	}

	// 处理新 token
	return m.withLock(ctx, token, func() error {
		newBot, err := xbot.NewBot(companyID, agentId, token, m.webhookUrl, m.botHandlerFunc, ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("UpdateToken failed to create bot %s: %v", base.MaskToken(token), err)
			return err
		}

		// 检查bot是否已绑定webhook，如果已绑定则删除
		webhookInfo, err := newBot.GetClient().GetWebhookInfo(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("UpdateToken failed to get webhook info: %v", err)
			return err
		}
		if webhookInfo.URL != "" {
			logx.WithContext(ctx).Infof("UpdateToken bot has webhook bound, deleting webhook: %s", webhookInfo.URL)
			if _, err = newBot.GetClient().DeleteWebhook(ctx, &bot.DeleteWebhookParams{
				DropPendingUpdates: false,
			}); err != nil {
				logx.WithContext(ctx).Errorf("UpdateToken failed to delete existing webhook: %v", err)
				return err
			}
		}

		if err = newBot.Start(ctx); err != nil {
			logx.WithContext(ctx).Errorf("UpdateToken failed to start bot %s: %v", base.MaskToken(token), err)
			return err
		}

		// 保存到 Redis
		info := &botInfo{
			Token:       token,
			CompanyID:   companyID,
			AgentID:     agentId,
			Description: des,
			Running:     true,
		}
		if err := m.setBotInfo(ctx, info); err != nil {
			logx.WithContext(ctx).Errorf("UpdateToken failed to save bot info to redis: %v", err)
		}

		// 保存到本地缓存
		m.setLocalCache(token, newBot)

		return nil
	})
}

// DeleteBot 根据token删除Bot，会停止Bot并从管理器中移除
func (m *BotManager) DeleteBot(ctx context.Context, token string) error {
	logx.WithContext(ctx).Debugf("DeleteToken token: %s", base.MaskToken(token))

	return m.withLock(ctx, token, func() error {
		// 先检查本地缓存
		if tgBot, ok := m.getLocalCache(token); ok {
			if err := tgBot.Stop(ctx); err != nil {
				logx.WithContext(ctx).Errorf("DeleteToken failed to stop bot from cache: %v, try to create new instance", err)
				// 停止失败，尝试创建新实例来停止
				m.tryStopBotByNewInstance(ctx, token, tgBot.GetCompanyID(), tgBot.GetAgentID())
			}
			m.deleteLocalCache(token)

			// 从 Redis 删除
			if err := m.deleteBotInfo(ctx, token); err != nil {
				logx.WithContext(ctx).Errorf("DeleteBot failed to delete bot info from redis: %v", err)
			}

			logx.WithContext(ctx).Infof("DeleteToken successfully removed bot with token: %s", base.MaskToken(token))
			return nil
		}

		// 本地缓存没有，从 Redis 或数据库获取
		info, err := m.getBotInfo(ctx, token)
		if err != nil {
			logx.WithContext(ctx).Errorf("DeleteBot failed to get bot info: %v", err)
			return fmt.Errorf("DeleteToken failed to get bot token(%s)", base.MaskToken(token))
		}
		if info == nil {
			return fmt.Errorf("DeleteToken failed to get bot token(%s)", base.MaskToken(token))
		}

		// 如果 bot 没有在运行，直接删除记录
		if !info.Running {
			if delErr := m.deleteBotInfo(ctx, token); delErr != nil {
				logx.WithContext(ctx).Errorf("DeleteBot failed to delete bot info from redis: %v", delErr)
				return delErr
			}
			logx.WithContext(ctx).Infof("DeleteToken successfully removed non-running bot with token: %s", base.MaskToken(token))
			return nil
		}

		// 创建实例用于停止
		tgBot, err := xbot.NewBot(info.CompanyID, info.AgentID, info.Token, m.webhookUrl, m.botHandlerFunc, ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("DeleteBot failed to create bot: %v, delete directly", err)
			// 创建失败，直接删除记录
			if delErr := m.deleteBotInfo(ctx, token); delErr != nil {
				logx.WithContext(ctx).Errorf("DeleteBot failed to delete bot info from redis: %v", delErr)
			}
			logx.WithContext(ctx).Infof("DeleteToken removed bot with token (create failed): %s", base.MaskToken(token))
			return nil
		}

		// 停止Bot
		if err = tgBot.Stop(ctx); err != nil {
			logx.WithContext(ctx).Errorf("DeleteToken failed to stop bot: %v, try to create new instance", err)
			// 停止失败，尝试创建新实例来停止
			m.tryStopBotByNewInstance(ctx, token, info.CompanyID, info.AgentID)
		}

		// 无论停止成功与否，都删除记录
		if err = m.deleteBotInfo(ctx, token); err != nil {
			logx.WithContext(ctx).Errorf("DeleteBot failed to delete bot info from redis: %v", err)
		}

		logx.WithContext(ctx).Infof("DeleteToken successfully removed bot with token: %s", base.MaskToken(token))
		return nil
	})
}

// tryStopBotByNewInstance 尝试创建新实例来停止 bot
func (m *BotManager) tryStopBotByNewInstance(ctx context.Context, token string, companyID, agentID int64) {
	newBot, err := xbot.NewBot(companyID, agentID, token, m.webhookUrl, m.botHandlerFunc, ctx)
	if err != nil {
		logx.WithContext(ctx).Errorf("tryStopBotByNewInstance failed to create new bot instance: %v", err)
		return
	}

	if stopErr := newBot.Stop(ctx); stopErr != nil {
		logx.WithContext(ctx).Errorf("tryStopBotByNewInstance failed to stop bot with new instance: %v", stopErr)
	} else {
		logx.WithContext(ctx).Infof("tryStopBotByNewInstance successfully stopped bot with new instance: %s", base.MaskToken(token))
	}
}

// AddBot 添加单个Bot到管理器中
func (m *BotManager) AddBot(ctx context.Context, companyID, agentId int64, token string) error {
	logx.WithContext(ctx).Debugf("AddBot companyID: %d, token: %s", companyID, base.MaskToken(token))

	return m.withLock(ctx, token, func() error {
		// 检查本地缓存是否已存在
		if tgInfo, ok := m.getLocalCache(token); ok {
			if tgInfo.IsRunning() {
				logx.WithContext(ctx).Errorf("AddBot failed to add, existing bot token(%s) in local cache, companyId(%d)", base.MaskToken(token), companyID)
				return nil
			}
		}

		// 检查 Redis 中是否已存在
		// 本地缓存没有，从 Redis 获取
		tgInfo, err := m.getBotInfo(ctx, token)
		if err != nil {
			logx.WithContext(ctx).Errorf("GetBot failed to get bot info from redis: %v", err)
			return nil
		}

		if tgInfo != nil && tgInfo.Running {
			logx.WithContext(ctx).Errorf("AddBot failed to add, existing bot token(%s), companyId(%d)", base.MaskToken(token), companyID)
			return nil
		}

		// 创建新的Bot实例
		b, err := xbot.NewBot(companyID, agentId, token, m.webhookUrl, m.botHandlerFunc, ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("AddBot failed to create bot: %v", err)
			return err
		}

		// 启动Bot
		if err = b.Start(ctx); err != nil {
			logx.WithContext(ctx).Errorf("AddBot failed to start bot: %v", err)
			return err
		}

		// 保存到 Redis
		info := &botInfo{
			Token:     token,
			CompanyID: companyID,
			AgentID:   agentId,
			Running:   true,
		}
		if err := m.setBotInfo(ctx, info); err != nil {
			logx.WithContext(ctx).Errorf("AddBot failed to save bot info to redis: %v", err)
		}

		// 保存到本地缓存
		m.setLocalCache(token, b)

		logx.WithContext(ctx).Infof("AddBot successfully added bot with token: %s", base.MaskToken(token))
		return nil
	})
}

func (m *BotManager) UpdateDes(ctx context.Context, token, des string) error {
	logx.WithContext(ctx).Debugf("UpdateDes token: %s, des: %s", base.MaskToken(token), des)
	if token == "" {
		logx.WithContext(ctx).Errorf("UpdateDes token(%s) err!", base.MaskToken(token))
		return fmt.Errorf("UpdateDes token(%s) err", base.MaskToken(token))
	}

	return m.withLock(ctx, token, func() error {
		var exitBot *xbot.Bot

		// 先从本地缓存获取
		if b, ok := m.getLocalCache(token); ok {
			exitBot = b
		} else {
			// 本地没有，从 Redis 获取
			info, err := m.getBotInfo(ctx, token)
			if err != nil {
				logx.WithContext(ctx).Errorf("UpdateDes failed to get bot info from redis: %v", err)
				return fmt.Errorf("UpdateDes failed to get bot token(%s)", base.MaskToken(token))
			}
			if info == nil {
				return fmt.Errorf("UpdateDes failed to get bot token(%s)", base.MaskToken(token))
			}

			exitBot, err = m.createBotFromInfo(ctx, info)
			if err != nil {
				return fmt.Errorf("UpdateDes failed to create bot: %w", err)
			}

			// 保存到本地缓存
			m.setLocalCache(token, exitBot)
		}

		if des == "" {
			logx.WithContext(ctx).Infof("UpdateDes bot desc nil")
		}

		// 设置机器人描述
		descriptionParams := &bot.SetMyDescriptionParams{
			Description: des,
		}

		success, descErr := exitBot.GetClient().SetMyDescription(ctx, descriptionParams)
		if descErr != nil {
			logx.WithContext(ctx).Errorf("UpdateDes set bot desc err desc(%s) err(%v)", des, descErr)
			return descErr
		} else if !success {
			logx.WithContext(ctx).Errorf("UpdateDes set bot desc fail desc(%s)", des)
		}

		// 更新 Redis 中的描述
		info, err := m.getBotInfo(ctx, token)
		if err != nil {
			logx.WithContext(ctx).Errorf("UpdateDes failed to get bot info from redis: %v", err)
		} else if info != nil {
			info.Description = des
			if err = m.setBotInfo(ctx, info); err != nil {
				logx.WithContext(ctx).Errorf("UpdateDes failed to update bot info in redis: %v", err)
			}
		}

		return nil
	})
}
