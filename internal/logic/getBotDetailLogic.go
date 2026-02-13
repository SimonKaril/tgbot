package logic

import (
	"context"

	"git.168tzi.com/cash/common/svcErr"
	"gorm.io/gorm"

	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/pkg/errors"
	"github.com/samber/lo"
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
	if in.CompanyId == 0 {
		l.Logger.Errorf("GetBotDetail param err in(%+v)", in)
		return &tgbot.GetBotDetailResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}
	// 获取tgbot详情
	info, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
	if err != nil || info == nil {
		l.Logger.Errorf("GetBotDetail TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId failed to find xbot companyId(%d) agentId(%d) botId(%d) err(%+v)", in.CompanyId, in.AgentId, in.BotId, err)
		return &tgbot.GetBotDetailResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}
	// 获取tgbot所有菜单
	menus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
	if err != nil {
		l.Logger.Errorf("GetBotDetail TgBotMenusDao.FindByCompanyIDAndAgentIDAndBotId failed to find xbot companyId(%d) agentId(%d) botId(%d) err(%+v)", in.CompanyId, in.AgentId, in.BotId, err)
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

	pushbotInfo, err := l.getPushbotInfo(info.ID, int32(info.BotType))
	if err != nil {
		l.Logger.Errorf("GetBotDetail getPushbotInfo failed to find xbot companyId(%d) err(%+v)", in.CompanyId, err)
		return &tgbot.GetBotDetailResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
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
		BotTag:       int32(info.BotType),
		PushConfig:   pushbotInfo,
	}, nil
}

func (l *GetBotDetailLogic) getPushbotInfo(botID int64, botType int32) (*tgbot.PushbotInfo, error) {
	if botType != int32(model.BotTypePush) {
		return nil, nil
	}
	pushExtra, err := l.svcCtx.DBOperator.TgBotPushExtraDao.FindByBotID(l.ctx, botID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		l.Logger.Errorf("GetBotDetail TgBotPushExtraDao.FindByBotID failed to find xbot companyId(%d) err(%+v)", botID, err)
		return nil, err
	}
	if pushExtra == nil {
		return nil, nil
	}

	pushCategoryData := make(map[int32]*tgbot.PushCategory, 0)
	for _, item := range pushExtra.PushContent.Data() {
		if _, ok := pushCategoryData[item.Category]; !ok {
			pushCategoryData[item.Category] = &tgbot.PushCategory{
				CategoryType: item.Category,
				Title:        item.CategoryName,
				Sort:         item.CategorySortOrder,
			}
		}
		if len(pushCategoryData[item.Category].Contents) == 0 {
			pushCategoryData[item.Category].Contents = make([]*tgbot.PushContent, 0)
		}

		pushCategoryData[item.Category].Contents = append(pushCategoryData[item.Category].Contents, &tgbot.PushContent{
			Title:  item.Title,
			Status: item.Status,
			Sort:   item.TitleSortOrder,
		})
	}

	pushCategories := lo.MapToSlice(pushCategoryData, func(key int32, value *tgbot.PushCategory) *tgbot.PushCategory {
		return value
	})

	return &tgbot.PushbotInfo{
		PushCycle:    pushExtra.PushCycle,
		PushTimezone: pushExtra.PublishTimeZone,
		PushTime:     pushExtra.PublishTime,
		Receivers:    pushExtra.ReceiverIDs,
		Categories:   pushCategories,
	}, nil
}
