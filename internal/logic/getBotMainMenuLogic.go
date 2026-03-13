package logic

import (
	"context"

	"git.168tzi.com/cash/common/svcErr"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBotMainMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBotMainMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBotMainMenuLogic {
	return &GetBotMainMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取bot所有主菜单
func (l *GetBotMainMenuLogic) GetBotMainMenu(in *tgbot.GetMainMenuRequest) (*tgbot.GetMainMenuResponse, error) {
	if in.CompanyId <= 0 && in.Token == "" {
		l.Logger.Errorf("GetBotMainMenu param err in(%+v)", in)
		return &tgbot.GetMainMenuResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}
	if in.CompanyId > 0 {
		// 获取所有菜单
		menus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyIDAndAgentID(l.ctx, in.CompanyId, in.AgentId)
		if err != nil || menus == nil {
			l.Logger.Errorf("GetBotMainMenu failed to find menus companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
			return &tgbot.GetMainMenuResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
			}, nil
		}
		mainMenus := make([]*tgbot.SonMenuData, 0)
		for _, menu := range *menus {
			if menu.ParentID != 0 {
				continue
			}
			mainMenus = append(mainMenus, &tgbot.SonMenuData{
				Id:       menu.ID,
				MenuName: menu.Name,
				Type:     menu.Type,
				Sorting:  menu.SortOrder,
				Enabled:  menu.Enabled,
				SortBy:   menu.SortBy,
				ParentId: menu.ParentID,
			})
		}

		return &tgbot.GetMainMenuResponse{
			BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
			MainMenus:    mainMenus,
		}, nil
	}
	if in.Token != "" {
		// 通过token获取的先不需要
	}

	return &tgbot.GetMainMenuResponse{}, nil
}
