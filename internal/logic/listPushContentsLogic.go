package logic

import (
	"context"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/dto"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"gorm.io/gorm"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPushContentsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPushContentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPushContentsLogic {
	return &ListPushContentsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取推送配置列表
func (l *ListPushContentsLogic) ListPushContents(in *tgbot.ListPushBotContentsRequest) (*tgbot.ListPushBotContentsResponse, error) {
	contents, err := l.svcCtx.DBOperator.TgBotPushContentsDao.FindAll(l.ctx)
	if err != nil && err != gorm.ErrRecordNotFound {
		l.Logger.Errorw("ListPushContents error", logx.Field("error", err))
		return &tgbot.ListPushBotContentsResponse{
			BaseResp: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}

	rpcCategories := dto.ParsePushContent2Rpc(contents)

	return &tgbot.ListPushBotContentsResponse{
		BaseResp:   packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		Categories: rpcCategories,
	}, nil
}
