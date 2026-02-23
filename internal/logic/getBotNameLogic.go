package logic

import (
	"context"
	"fmt"
	"time"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/stores/redis"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBotNameLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBotNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBotNameLogic {
	return &GetBotNameLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

const (
	RedisBotNameKey = "user_id:%d&company_id:%d&agent_id:%d&bot_token:%s"
)

func (l *GetBotNameLogic) getKey(userId, companyID, agentID int64, botToken string) string {
	return fmt.Sprintf(RedisBotNameKey, userId, companyID, agentID, botToken)
}

// 获取bot name
func (l *GetBotNameLogic) GetBotName(in *tgbot.GetBotNameRequest) (*tgbot.GetBotNameResponse, error) {
	if in.BotToken == "" {
		l.Logger.Errorf("GetBotName param err in(%+v)", in)
		return &tgbot.GetBotNameResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}

	// 从redis获取上次获取时间
	lastGetTimeStr, err := l.svcCtx.CacheOperator.TgBotCache.GetNameTime(l.ctx, l.getKey(in.UserId, in.CompanyId, in.AgentId, in.BotToken))
	if err != nil && !errors.Is(err, redis.Nil) {
		l.Logger.Errorf("GetBotName GetNameTime fail to get name time in cache, in(%+v) err(%+v)", in, err)
		return &tgbot.GetBotNameResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorRedis, svcErr.ErrorRedisTxt),
		}, nil
	}
	// 上次有获取过且没过期则判断时间
	if len(lastGetTimeStr) > 0 {
		lastGetTime, parseErr := time.Parse(base.TimeFormatLayout, lastGetTimeStr)
		if parseErr != nil {
			l.Logger.Errorf("GetBotName GetNameTime fail to parse time, in(%+v) lastGetTimeStr(%s) err(%+v)", in, lastGetTimeStr, err)
			return &tgbot.GetBotNameResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt),
			}, nil
		}
		currentTime := time.Now()
		// 判断时间差是否大于30秒
		if currentTime.Sub(lastGetTime) < base.GetNameExpire*time.Second {
			return &tgbot.GetBotNameResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorTgBotGetNameTimeErr, svcErr.ErrorTgBotGetNameTimeErrTxt),
			}, nil
		}
	}

	name, err := l.svcCtx.BotManager.GetName(l.ctx, in.BotToken)
	if err != nil {
		l.Logger.Errorf("GetBotName GetName err in(%+v), err(%+v)", in, err)
		return &tgbot.GetBotNameResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt),
		}, nil
	}
	if name == "" {
		l.Logger.Errorf("GetBotName GetName err name nil in(%+v), err(%+v)", in, err)
		return &tgbot.GetBotNameResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorTgBotTokenIllegal, svcErr.ErrorTgBotTokenIllegalTxt),
		}, nil
	}

	if err = l.svcCtx.CacheOperator.TgBotCache.SetNameTime(l.ctx, l.getKey(in.UserId, in.CompanyId, in.AgentId, in.BotToken)); err != nil {
		l.Logger.Errorf("GetBotName SetNameTime fail to set name time in cache, in(%+v) err(%+v)", in, err)
		return &tgbot.GetBotNameResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorRedis, svcErr.ErrorRedisTxt),
		}, nil
	}

	return &tgbot.GetBotNameResponse{
		BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		Name:         name,
	}, nil
}
