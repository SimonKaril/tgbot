package logic

import (
	"context"
	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBotDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBotDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBotDetailLogic {
	return &GetBotDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取bot详情
func (l *GetBotDetailLogic) GetBotDetail(in *tgbot.GetBotDetailRequest) (*tgbot.GetBotDetailResponse, error) {
	traceId := ""

	// 尝试从上下文中获取X-Trace-ID
	if val := l.ctx.Value("X-Trace-ID"); val != nil {
		if str, find := val.(string); find && str != "" {
			traceId = str
		}
	}
	if traceId == "" {
		l.Logger.Errorf("BotCallback traceId empty")
		return nil, nil
	}
	if in.CompanyId == 0 {
		l.Logger.Errorf("GetBotDetail param err in(%+v)", in)
		return &tgbot.GetBotDetailResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}
	// 获取tgbot详情
	info, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil || info == nil {
		l.Logger.Errorf("GetBotDetail TgBotTokensDao.FindByCompanyID failed to find xbot companyId(%d) err(%+v)", in.CompanyId, err)
		return &tgbot.GetBotDetailResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}
	// 获取tgbot所有菜单
	menus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyID(l.ctx, in.CompanyId)
	if err != nil {
		l.Logger.Errorf("GetBotDetail TgBotMenusDao.FindByCompanyID failed to find xbot companyId(%d) err(%+v)", in.CompanyId, err)
		return &tgbot.GetBotDetailResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}
	// 组装tgbot欢迎语
	welcConts := make([]*tgbot.ContentDetail, 0)
	for _, welcomeContent := range info.WelcomeContent {
		welcConts = append(welcConts, &tgbot.ContentDetail{
			LangType: welcomeContent.LangType,
			Text:     welcomeContent.Text,
			Url:      welcomeContent.Url,
		})
	}
	// 通过主菜单id获取详情
	menuIds := make([]int64, 0)
	for _, menu := range *menus {
		if menu.ParentID == 0 {
			menuIds = append(menuIds, menu.ID)
		}
	}
	menuConetnts, err := l.svcCtx.DBOperator.TgBotMenuContentsDao.FindByMenuIDs(l.ctx, menuIds)
	if err != nil {
		l.Logger.Errorf("GetBotDetail TgBotMenuContentsDao.FindByMenuIDs failed to find xbot companyId(%d) err(%+v)", in.CompanyId, err)
		return &tgbot.GetBotDetailResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}

	parentMenus := make([]*tgbot.SonMenuData, 0)
	// 获取主菜单详情
	for _, menu := range *menus {
		if menu.ParentID != 0 {
			continue
		}
		welcCont := make([]*tgbot.ContentDetail, 0)
		// 已经通过id过滤过了，数据不会多
		for _, menuContent := range *menuConetnts {
			if menuContent.MenuID != menu.ID {
				continue
			}
			for _, content := range menuContent.Content {
				welcCont = append(welcCont, &tgbot.ContentDetail{
					LangType: content.LangType,
					Text:     content.Text,
					Url:      content.Url,
				})
			}
		}
		parentMenus = append(parentMenus, &tgbot.SonMenuData{
			Id:       menu.ID,
			MenuName: menu.Name,
			Type:     menu.Type,
			Sorting:  menu.SortOrder,
			Enabled:  menu.Enabled,
			WelcCont: welcCont,
			SortBy:   menu.SortBy,
			ParentId: menu.ParentID,
		})
	}

	return &tgbot.GetBotDetailResponse{
		BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		BotName:      info.BotName,
		BotToken:     info.BotToken,
		Des:          info.Description,
		LangType:     info.DefLang,
		WelSwitch:    info.WelcomeSwitch,
		MenuSwitch:   info.MainMenuSwitch,
		WelcConts:    welcConts,
		Menus:        parentMenus,
	}, nil
}
