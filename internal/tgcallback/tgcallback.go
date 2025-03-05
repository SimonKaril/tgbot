package tgcallback

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"git.168tzi.com/cash/tgbot/internal/xbot/botmanager"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// StartWebhookServer 启动 Webhook 服务器来接收 Telegram 回调
// 注意：此函数应该在单独的 goroutine 中调用，因为它会阻塞当前线程
func StartWebhookServer(botGetter botmanager.BotGetter, port string) error {

	// 启动 HTTP 服务器以接收 Webhook 请求
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 读取请求体
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusInternalServerError)
			return
		}

		logx.Debugf("Received webhook request url: %s, body: %s", r.URL.Path, string(body))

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
		if bot, ok := botGetter.GetBot(context.Background(), botToken); ok {
			go bot.GetClient().ProcessUpdate(context.Background(), &update)
			return
		}

		logx.Errorf("Bot not found: %s", botToken)
	})

	logx.Infof("Starting webhook server on %s", port)
	return http.ListenAndServe(port, nil)
}
