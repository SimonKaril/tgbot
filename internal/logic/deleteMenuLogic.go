package logic

import (
	"context"
	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMenuLogic {
	return &DeleteMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除菜单
func (l *DeleteMenuLogic) DeleteMenu(in *tgbot.DeleteMenuRequest) (*tgbot.BaseResponse, error) {
	if in == nil || in.MenuId <= 0 || in.CompanyId <= 0 {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, nil
	}
	// 判断tgbot是否存在
	_, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorSystem,
			Message: svcErr.ErrorSystemTxt,
		}, nil
	}

	// 获取菜单
	info, err := l.svcCtx.DBOperator.TgBotMenusDao.FindOne(l.ctx, in.MenuId)
	if err != nil {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorSystem,
			Message: svcErr.ErrorSystemTxt,
		}, nil
	}
	if info.CompanyID != in.CompanyId {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorParam,
			Message: svcErr.ErrorParamTxt,
		}, nil
	}

	err = l.svcCtx.DBOperator.TgBotMenusDao.Delete(l.ctx, in.MenuId)
	if err != nil {
		return &tgbot.BaseResponse{
			Code:    svcErr.SvcErrorSystem,
			Message: svcErr.ErrorSystemTxt,
		}, nil
	}

	return &tgbot.BaseResponse{
		Code:    svcErr.Success,
		Message: svcErr.SuccessTxt,
	}, nil
}
