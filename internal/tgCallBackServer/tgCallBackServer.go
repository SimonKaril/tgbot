package tgCallBackServer

import (
	"context"
	"encoding/json"
	"git.168tzi.com/cash/tgbot/internal/botmanager"
	"git.168tzi.com/cash/tgbot/internal/config"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
	"io"
	"net/http"
	"strings"
)

type TgCallBackServer struct {
	botManager *botmanager.BotManager
	config     config.Config
}

func NewBotManager(botManager *botmanager.BotManager, config config.Config) *TgCallBackServer {
	return &TgCallBackServer{
		botManager: botManager,
		config:     config,
	}
}

// StartWebhookServer 启动 Webhook 服务器来接收 Telegram 回调
// 注意：此函数应该在单独的 goroutine 中调用，因为它会阻塞当前线程
func (h *TgCallBackServer) StartWebhookServer() error {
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
		botMap := h.botManager.GetBotMap()
		if bot, ok := botMap[botToken]; ok {
			go bot.GetClient().ProcessUpdate(context.Background(), &update)
		}
	})

	logx.Infof("Starting webhook server on %s", h.config.HttpCallBack.Port)
	return http.ListenAndServe(h.config.HttpCallBack.Port, nil)
}
