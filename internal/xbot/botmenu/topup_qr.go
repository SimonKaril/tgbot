package botmenu

import (
	"bytes"
	"context"
	"regexp"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/rpcclient"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/skip2/go-qrcode"
	"github.com/zeromicro/go-zero/core/logx"
)

var topupQRPlaceholderRe = regexp.MustCompile(`\{\{\s*` + regexp.QuoteMeta(base.FunctionKeyGenerateTopupQRImg) + `\s*\}\}`)

// templateRequestsTopupQR 判断模板是否包含充值二维码占位符。
func templateRequestsTopupQR(text string) bool {
	return topupQRPlaceholderRe.MatchString(text)
}

// resolveTopupAddress 根据充值配置 ID 获取链上充值地址。
func resolveTopupAddress(ctx context.Context, rpc *rpcclient.RpcClient, depositConfigID int64) string {
	if depositConfigID == 0 {
		return ""
	}
	config, err := rpc.GetCashflowClient().GetDepositConfig(ctx, &cashFlow.GetDepositConfigRequest{
		Id: depositConfigID,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("resolveTopupAddress GetDepositConfig err: %+v, depositConfigID: %d", err, depositConfigID)
		return ""
	}
	if config == nil || config.BaseResp.Code != svcErr.Success {
		logx.WithContext(ctx).Errorf("resolveTopupAddress GetDepositConfig failed, depositConfigID: %d", depositConfigID)
		return ""
	}
	deposit := config.GetDepositConfig()
	if deposit == nil || deposit.Extra == nil || deposit.Extra.SelfOperation == nil ||
		deposit.Extra.SelfOperation.CoinsAccount == nil {
		return ""
	}
	return deposit.Extra.SelfOperation.CoinsAccount.CoinsAddr
}

// buildTopupQRPNG 将充值地址编码为 PNG 二维码图片。
func buildTopupQRPNG(ctx context.Context, addr string) []byte {
	if addr == "" {
		return nil
	}
	png, err := qrcode.Encode(addr, qrcode.Medium, 256)
	if err != nil {
		logx.WithContext(ctx).Errorf("buildTopupQRPNG Encode err: %v, addrLen: %d", err, len(addr))
		return nil
	}
	return png
}

// sendTopupMenuContent 发送充值自营文案：有二维码时 SendPhoto（caption 为正文），否则 SendMessage。
func sendTopupMenuContent(ctx context.Context, b *bot.Bot, chatID int64, text string, entities []models.MessageEntity, qrPNG []byte) error {
	if len(qrPNG) > 0 {
		photoParams := &bot.SendPhotoParams{
			ChatID: chatID,
			Photo: &models.InputFileUpload{
				Filename: "topup_qr.png",
				Data:     bytes.NewReader(qrPNG),
			},
			Caption: text,
		}
		if len(entities) > 0 {
			photoParams.CaptionEntities = entities
		}
		_, err := b.SendPhoto(ctx, photoParams)
		if err != nil {
			logx.WithContext(ctx).Errorf("sendTopupMenuContent SendPhoto err: %v, chatID: %d", err, chatID)
			return err
		}
		return nil
	}

	params := &bot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	}
	if len(entities) > 0 {
		params.Entities = entities
	}
	_, err := b.SendMessage(ctx, params)
	if err != nil {
		logx.WithContext(ctx).Errorf("sendTopupMenuContent SendMessage err: %v, chatID: %d", err, chatID)
	}
	return err
}
