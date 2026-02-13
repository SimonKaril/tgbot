package xbot

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/go-telegram/bot"
	"github.com/zeromicro/go-zero/core/logx"
)

func TestBot(t *testing.T) {
	ctx := context.Background()
	token := "8209567412:AAFoiQRdCKtQynm3DJ3bq6vIjeY6b1mYmNw"
	client, err := bot.New(token)
	if err != nil {
		logx.WithContext(ctx).Errorf("TestBot failed to create telegram xbot: %v", err)
		t.Fatalf("TestBot failed: %v", err)
	}
	// 目标用户（chat_id）
	userIDs := []int64{
		5000536843,
	}

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		<-ticker.C
		for _, uid := range userIDs {
			_, err := client.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: uid,
				Text:   "⏰ 定时消息：来自 go-telegram/bot",
			})
			if err != nil {
				log.Println("send failed:", err)
			}
		}
	}
}
