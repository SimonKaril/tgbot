package logic

import (
	"context"
	"sort"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"

	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBotSonMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBotSonMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBotSonMenuLogic {
	return &GetBotSonMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取指定菜单
func (l *GetBotSonMenuLogic) GetBotSonMenu(in *tgbot.GetSonMenuRequest) (*tgbot.GetSonMenuResponse, error) {
	if in.MenuId == 0 || in.CompanyId == 0 {
		l.Logger.Errorf("GetBotSonMenu param err in(%+v)", in)
		return &tgbot.GetSonMenuResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}
	// 获取菜单，子菜单也需要获取
	menus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByIDAndParentId(l.ctx, in.MenuId)
	if err != nil {
		l.Logger.Errorf("GetBotSonMenu TgBotMenusDao.FindByIDAndParentId err in(%+v), err(%+v)", in, err)
		return &tgbot.GetSonMenuResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt),
		}, nil
	}
	// 当前传入菜单
	var menu model.TgBotMenu
	// 所有子菜单
	sonMenus := make([]*tgbot.SonMenuData, 0)
	// 获取所有菜单id
	menuIds := make([]int64, 0)
	for _, v := range *menus {
		// 验证菜单是否属于指定的 companyId 和 agentId
		if v.CompanyID != in.CompanyId {
			l.Logger.Errorf("GetBotSonMenu company id err in(%+v),menu(%+v)", in, v)
			continue
		}
		if v.AgentID != in.AgentId {
			l.Logger.Errorf("GetBotSonMenu agent id err in(%+v),menu(%+v)", in, v)
			continue
		}
		// 获取当前菜单
		if v.ID == in.MenuId {
			menu = v
		} else {
			sonMenus = append(sonMenus, &tgbot.SonMenuData{
				Id:       v.ID,
				MenuName: v.Name,
				Type:     v.Type,
				Sorting:  v.SortOrder,
				Enabled:  v.Enabled,
				SortBy:   v.SortBy,
				ParentId: v.ParentID,
			})
		}
		menuIds = append(menuIds, v.ID)
	}
	// 当前菜单不能没有
	if menu.ID == 0 {
		l.Logger.Errorf("GetBotSonMenu menu id err in(%+v)", in)
		return &tgbot.GetSonMenuResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}

	// 获取菜单内容
	content, err := l.svcCtx.DBOperator.TgBotMenuContentsDao.FindByMenuIDs(l.ctx, menuIds)
	if err != nil {
		l.Logger.Errorf("GetBotSonMenu TgBotMenuContentsDao.FindByMenuID err in(%+v), err(%+v)", in, err)
		return &tgbot.GetSonMenuResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt),
		}, nil
	}

	// 组装数据
	welcContMap := make(map[int64][]*tgbot.ContentDetail)
	extraContMap := make(map[int64][]*tgbot.ContentDetail)
	phoneConfigEnabledMap := make(map[int64]int32)
	urlMap := make(map[int64]string)
	for _, v := range *content {
		logx.WithContext(l.ctx).Infof("GetBotSonMenu menuID(%d) Content(%d) ExtraContent(%d) PhoneConfig(%d)",
			v.MenuID, len(v.Content), len(v.ExtraContent), v.PhoneConfigEnabled)
		// 主内容
		for _, vv := range v.Content {
			langtype := base.CorrectLangType(vv.LangType)
			welcContMap[v.MenuID] = append(welcContMap[v.MenuID], &tgbot.ContentDetail{
				LangType: langtype,
				Text:     vv.Text,
				Url:      vv.Url,
			})
		}
		// 完成信息（ExtraContent）
		for _, vv := range v.ExtraContent {
			langtype := base.CorrectLangType(vv.LangType)
			extraContMap[v.MenuID] = append(extraContMap[v.MenuID], &tgbot.ContentDetail{
				LangType: langtype,
				Text:     vv.Text,
				Url:      vv.Url,
			})
		}
		// 手机号配置开关
		phoneConfigEnabledMap[v.MenuID] = v.PhoneConfigEnabled
		urlMap[v.MenuID] = v.Url
	}

	// 组装子菜单内容数据
	for _, v := range sonMenus {
		if welcContMap[v.Id] != nil {
			v.WelcCont = welcContMap[v.Id]
		}
	}
	// 获取当前菜单内容
	menuContent := make([]*tgbot.ContentDetail, 0)
	if welcContMap[menu.ID] != nil && len(welcContMap[menu.ID]) > 0 {
		menuContent = append(menuContent, welcContMap[menu.ID]...)
	}

	// 获取当前菜单的子菜单多语言标题
	subTitle := make([]*tgbot.TitleDetail, 0)
	for _, v := range *content {
		if v.MenuID != menu.ID {
			continue
		}
		for _, t := range v.SubTitle {
			subTitle = append(subTitle, &tgbot.TitleDetail{
				LangType: base.CorrectLangType(t.LangType),
				Text:     t.Text,
			})
		}
	}

	// 根据sorting进行排序
	sort.Slice(sonMenus, func(i, j int) bool {
		if sonMenus[i].Sorting == sonMenus[j].Sorting {
			return sonMenus[i].SortBy < sonMenus[j].SortBy
		}
		return sonMenus[i].Sorting < sonMenus[j].Sorting
	})

	// 获取充值配置（菜单类型为充值时）
	var rechargeConfigs []*tgbot.RechargeConfig
	if menu.Type == base.MenuTypeTopup {
		configs, err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.FindByMenuID(l.ctx, menu.ID)
		if err != nil {
			l.Logger.Errorf("GetBotSonMenu FindByMenuID err menuID(%d) err(%+v)", menu.ID, err)
		} else {
			// 从 RPC 查询充值配置的别名和支付模式
			rpcCli := l.svcCtx.RpcCli.GetCashflowClient()
			for _, cfg := range configs {
				aliasName := cfg.AliasName
				payMode := cfg.PayMode

				if rpcCli != nil && cfg.DepositConfigID > 0 {
					depositConfigResp, rpcErr := rpcCli.GetDepositConfig(l.ctx, &cashFlow.GetDepositConfigRequest{Id: cfg.DepositConfigID})
					if rpcErr == nil && depositConfigResp != nil && depositConfigResp.DepositConfig != nil {
						dc := depositConfigResp.DepositConfig
						// 从 PayMode 获取别名
						if dc.PayMode != nil {
							if dc.PayMode.Alias != "" {
								aliasName = dc.PayMode.Alias
							}
							// PayMode 名称
							if dc.PayMode.Names != nil {
								if name, ok := dc.PayMode.Names["en"]; ok && name != "" {
									payMode = name
								}
							}
						}
					}
				}

				rechargeConfigs = append(rechargeConfigs, &tgbot.RechargeConfig{
					Id:              cfg.ID,
					BotId:           cfg.BotID,
					CompanyId:       cfg.CompanyID,
					MuneId:          cfg.MenuID,
					WalletType:      cfg.WalletType,
					ChannelType:     cfg.ChannelType,
					DepositConfigId: cfg.DepositConfigID,
					PayMode:         payMode,
					AliasName:       aliasName,
					SortOrder:       cfg.SortOrder,
					Status:          cfg.Status,
				})
			}
		}
	}

	return &tgbot.GetSonMenuResponse{
		BaseResponse:       packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		MenuName:           menu.Name,
		Type:               menu.Type,
		Content:            menuContent,
		SonMenus:           sonMenus,
		SubTitle:           subTitle,
		RechargeConfigs:    rechargeConfigs,
		ExtraContent:       extraContMap[menu.ID],
		PhoneConfigEnabled: phoneConfigEnabledMap[menu.ID],
		Url:                urlMap[menu.ID],
	}, nil
}
