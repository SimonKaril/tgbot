package logic

import (
	"context"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"github.com/pkg/errors"
	"gorm.io/gorm"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddBotLogic {
	return &AddBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 添加Bot
func (l *AddBotLogic) AddBot(in *tgbot.AddBotRequest) (*tgbot.BaseResponse, error) {
	if in.BotToken == "" || in.CompanyId == 0 || in.DefLang == "" || in.WelSwitch == 0 || in.MenuSwitch == 0 {
		l.Logger.Errorf("AddBot param err in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	// 检查MenuLocations是否符合要求
	if in.MenuLocations != nil && len(in.MenuLocations) > 0 {
		if err := CheckMenuLocationsSequence(in.MenuLocations); err != nil {
			l.Logger.Errorf("AddBot MenuLocations validation failed: %v", err)
			return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
		}
	}

	// 先判断是否存在
	botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		l.Logger.Errorf("AddBot FindByCompanyID err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	isCreate := false
	// 已存在则修改
	if botInfo.BotToken == "" {
		l.Logger.Errorf("AddBot FindByCompanyID bot exited in(%+v)", in)
		isCreate = true
	}
	botName := ""
	if isCreate || botInfo.BotToken != in.BotToken {
		botName, err = l.svcCtx.BotManager.GetName(l.ctx, in.BotToken)
		if err != nil {
			l.Logger.Errorf("AddBot GetName err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	}

	if isCreate {
		// 创建bot
		result, createErr := l.createBot(in, botName)
		if createErr != nil {
			return result, nil
		}
	} else {
		// 修改bot
		result, updateErr := l.updateBot(in, botInfo, botName)
		if updateErr != nil {
			return result, nil
		}
	}

	if in.MenuLocations != nil && len(in.MenuLocations) > 0 {
		// 传了菜单需要修改
		menus := make([]model.TgBotMenu, len(in.MenuLocations))
		for _, v := range in.MenuLocations {
			menus = append(menus, model.TgBotMenu{
				ID:        v.MenuId,
				Enabled:   v.Enabled,
				SortOrder: v.Sorting,
				SortBy:    v.SortBy,
			})
		}
		// 更新排序、开关
		err = l.svcCtx.DBOperator.TgBotMenusDao.UpdateSortOrderAndEnabledAndSortByByID(l.ctx, menus)
		if err != nil {
			l.Logger.Errorf("AddBot UpdateSortOrderAndEnabledAndSortByByID err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

// 创建bot
func (l *AddBotLogic) createBot(in *tgbot.AddBotRequest, botName string) (*tgbot.BaseResponse, error) {
	err := l.svcCtx.DBOperator.TgBotTokensDao.Create(l.ctx, model.TgBotToken{
		CompanyID:      in.CompanyId,
		BotName:        botName,
		BotToken:       in.BotToken,
		Description:    in.Des,
		DefLang:        in.DefLang,
		WelcomeSwitch:  in.WelSwitch,
		MainMenuSwitch: in.MenuSwitch,
		WelcomeContent: l.toSlice(in.WelcCont),
		Status:         base.Switch_On,
	})
	if err != nil {
		l.Logger.Errorf("AddBot Create err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), err
	}

	// 启动bot
	if err = l.svcCtx.BotManager.CreateToken(l.ctx, in.CompanyId, in.BotToken); err != nil {
		l.Logger.Errorf("AddBot CreateToken err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), err
	}
	return nil, nil
}

func (l *AddBotLogic) updateBot(in *tgbot.AddBotRequest, botInfo *model.TgBotToken, botName string) (*tgbot.BaseResponse, error) {
	err := l.svcCtx.DBOperator.TgBotTokensDao.Update(l.ctx, model.TgBotToken{
		ID:             botInfo.ID,
		CompanyID:      in.CompanyId,
		BotName:        botName,
		BotToken:       in.BotToken,
		Description:    in.Des,
		DefLang:        in.DefLang,
		WelcomeSwitch:  in.WelSwitch,
		MainMenuSwitch: in.MenuSwitch,
		WelcomeContent: l.toSlice(in.WelcCont),
		Status:         base.Switch_On,
	})
	if err != nil {
		l.Logger.Errorf("AddBot Update err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), err
	}
	if botInfo.BotToken != in.BotToken {
		// token有修改需重启
		if err = l.svcCtx.BotManager.UpdateToken(l.ctx, in.CompanyId, botInfo.BotToken, in.BotToken); err != nil {
			l.Logger.Errorf("AddBot UpdateToken err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), err
		}
	}
	return nil, nil
}

func (l *AddBotLogic) toSlice(ptrSlice []*tgbot.ContentDetail) []model.ContentDetail {
	res := make([]model.ContentDetail, len(ptrSlice))
	for i, v := range ptrSlice {
		res[i] = model.ContentDetail{
			LangType: v.LangType,
			Text:     v.Text,
			Url:      v.Url,
		}
	}
	return res
}
