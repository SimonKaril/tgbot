package logic

import (
	"context"
	"encoding/json"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/common/trace"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/go-telegram/bot/models"
	"github.com/zeromicro/go-zero/core/logx"
)

type BotCallbackLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBotCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BotCallbackLogic {
	return &BotCallbackLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Bot回调
func (l *BotCallbackLogic) BotCallback(in *tgbot.BotCallbackRequest) (*tgbot.BaseResponse, error) {
	// 解析请求体为 Update 对象
	var update models.Update
	if err := json.Unmarshal([]byte(in.Body), &update); err != nil {
		l.Logger.Errorf("BotCallback failed to parse request body : %+v", in.Body)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	messageJSON, err := json.Marshal(update)
	if err != nil {
		l.Logger.Errorf("BotCallback error marshalling message to JSON: %v", err)
	} else {
		l.Logger.Infof("BotCallback received webhook update: %s", messageJSON)
	}

	if bot, ok := l.svcCtx.BotManager.GetBot(l.ctx, in.Token); ok {
		traceId := trace.GetTraceIdFromContext(l.ctx)
		if traceId == "" {
			l.Logger.Errorf("BotCallback traceId empty")
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
		l.Logger.Errorf("BotCallback traceId(%s)", traceId)

		// 使用全新的上下文，而不是基于原有上下文
		newCtx := trace.NewContextWithTrace(l.ctx)

		// 必须使用新的上下文，旧的上下文会被取消
		go bot.GetClient().ProcessUpdate(newCtx, &update)
		return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
	}
	l.Logger.Errorf("BotCallback bot not found: %s", base.MaskToken(in.Token))

	return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
}
