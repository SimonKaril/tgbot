package logic

import (
	"context"
	"encoding/json"

	"git.168tzi.com/cash/common/svcErr"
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
		logx.WithContext(l.ctx).Errorf("BotCallback failed to parse request body : %+v", in.Body)
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, err
	}

	messageJSON, err := json.Marshal(update)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("BotCallback error marshalling message to JSON: %v", err)
	} else {
		logx.WithContext(l.ctx).Infof("BotCallback received webhook update: %s", messageJSON)
	}

	if bot, ok := l.svcCtx.BotManager.GetBot(l.ctx, in.Token); ok {
		// 必须使用新的上下文，旧的上下文会被取消
		go bot.GetClient().ProcessUpdate(context.Background(), &update)
		return &tgbot.BaseResponse{
			Code:    svcErr.Success,
			Message: svcErr.SuccessTxt,
		}, err
	}
	logx.WithContext(l.ctx).Infof("BotCallback bot not found: %s", in.Token)

	return &tgbot.BaseResponse{
		Code:    svcErr.SvcErrorParam,
		Message: svcErr.ErrorParamTxt,
	}, err
}
