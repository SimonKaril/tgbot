package botmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"git.168tzi.com/cash/tgbot/internal/config"
	"github.com/go-telegram/bot/models"

	"git.168tzi.com/cash/tgbot/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// BotManager 负责管理所有的Telegram Bot
type BotManager struct {
	botMap        map[string]*Bot
	botTokenModel model.BotTokenModel
	redisClient   *redis.Redis
	mutex         sync.RWMutex
	config        config.Config
}

// NewBotManager 创建一个新的BotManager
func NewBotManager(botTokenModel model.BotTokenModel, redisClient *redis.Redis, config config.Config) *BotManager {
	return &BotManager{
		botMap:        make(map[string]*Bot),
		botTokenModel: botTokenModel,
		redisClient:   redisClient,
		mutex:         sync.RWMutex{},
		config:        config,
	}
}

// LoadBot 程序启动时，加载所有状态开启的 bot, 会阻塞主进程
func (m *BotManager) LoadBot(ctx context.Context) error {

	pageSize := 100
	var offset int64 = 0

	for {
		botTokens, err := m.botTokenModel.FindAllEnabled(ctx, offset, pageSize)
		if err != nil {
			return fmt.Errorf("failed to find enabled bot tokens: %w", err)
		}

		if len(botTokens) == 0 {
			break
		}

		for _, botToken := range botTokens {
			bot, err := NewBot(botToken.CompanyID, botToken.BotToken, m.redisClient, m.botTokenModel, m.config)
			if err != nil {
				logx.Errorf("failed to create bot %s: %v", botToken.BotToken, err)
				continue
			}

			if err := bot.Start(ctx); err != nil {
				logx.Errorf("failed to start bot %s: %v", botToken.BotToken, err)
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
		logx.Errorf("bot not found")
		return nil, fmt.Errorf("bot not found")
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

// StartWebhookServer 启动 Webhook 服务器来接收 Telegram 回调
// 注意：此函数应该在单独的 goroutine 中调用，因为它会阻塞当前线程
func (m *BotManager) StartWebhookServer(ctx context.Context) error {
	// 启动 HTTP 服务器以接收 Webhook 请求
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 读取请求体
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusInternalServerError)
			return
		}

		// 解析请求体为 Update 对象
		var update models.Update
		if err := json.Unmarshal(body, &update); err != nil {
			http.Error(w, "Failed to parse request body", http.StatusBadRequest)
			return
		}

		messageJSON, err := json.Marshal(update)
		if err != nil {
			logx.Errorf("Error marshalling message to JSON: %v", err)
		} else {
			logx.Infof("Received webhook update: %s", messageJSON)
		}

		// 处理 Webhook 请求
		botToken := strings.TrimPrefix(r.URL.Path, "/")
		m.mutex.RLock() // 读取锁
		defer m.mutex.RUnlock()
		for _, botInfo := range m.botMap {
			if botInfo.token == botToken {
				// 使用 goroutine 处理更新以避免阻塞
				go botInfo.client.ProcessUpdate(context.Background(), &update)
				break
			}
		}
	})

	logx.Infof("Starting webhook server on %s", m.config.HttpCallBack.Domain)
	return http.ListenAndServe(m.config.HttpCallBack.Domain, nil)
}
