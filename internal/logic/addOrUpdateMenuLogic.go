package logic

import (
	"context"
	"encoding/json"
	"time"

	"github.com/samber/lo"

	"git.168tzi.com/cash/common/mq/mqLogic"
	"git.168tzi.com/cash/common/mq/mqMsg"
	"git.168tzi.com/cash/common/protocol/opsLog"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/pkg/errors"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddOrUpdateMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddOrUpdateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddOrUpdateMenuLogic {
	return &AddOrUpdateMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 添加、修改菜单
func (l *AddOrUpdateMenuLogic) AddOrUpdateMenu(in *tgbot.AddOrUpdateMenuRequest) (*tgbot.BaseResponse, error) {
	if in.CompanyId == 0 || in.MenuName == "" || in.Type == 0 || in.UserId == 0 {
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}

	// 检查MenuLocations是否符合要求
	if in.MenuLocations != nil && len(in.MenuLocations) > 0 {
		if err := CheckMenuLocationsSequence(in.MenuLocations); err != nil {
			l.Logger.Errorf("AddOrUpdateMenu MenuLocations validation failed: %v", err)
			return packageBaseResponse(svcErr.SvcErrorTgBotMenuWrongOrder, svcErr.ErrorTgBotMenuWrongOrderTxt), nil
		}
	}

	botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
	// 判断是否不存在该bot
	if err != nil || botInfo == nil {
		l.Logger.Errorf("AddOrUpdateMenu failed to find xbot companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	operatorInfo, err := l.svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.UserId})
	if err != nil || operatorInfo == nil {
		logx.WithContext(l.ctx).Errorf("AddOrUpdateMenu getOperatorInfo get user info err: %+v", err)
		return nil, err
	}

	// 获取所有菜单
	menus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyIdAndAgentId(l.ctx, in.CompanyId, in.AgentId)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu TgBotMenusDao.FindByCompanyIdAndAgentId err companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	resp := new(tgbot.BaseResponse)
	if in.MenuId <= 0 {
		for _, menu := range *menus {
			// 主菜单同级菜单不能同名
			if in.ParentId == menu.ParentID && in.MenuName == menu.Name {
				l.Logger.Errorf("AddOrUpdateMenu create same name menu(%d) in(%d)", menu, in)
				return packageBaseResponse(svcErr.SvcErrorTgBotSameName, svcErr.ErrorTgBotSameNameTxt), nil
			}
		}
		resp, err = l.addMenu(in, menus, botInfo)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu TgBotMenusDao.Create err companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		botInfo.UpdateBy = operatorInfo.User.Id
		botInfo.UpdateByAccount = operatorInfo.User.Account
		botInfo.UpdatedAt = time.Now().UnixMilli()
		err = l.svcCtx.DBOperator.TgBotTokensDao.Update(l.ctx, *botInfo)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu TgBotTokensDao.Update err companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		// 失效 bot info 缓存（UpdatedAt/UpdateBy 已变更）
		if l.svcCtx.MenuCacheSync != nil {
			l.svcCtx.MenuCacheSync.InvalidateBotInfo(l.ctx, botInfo.BotToken)
		}
	} else {
		// 先找出当前菜单（兜底，防止没传parentId）
		exitMenu, _ := lo.Find(*menus, func(menu model.TgBotMenu) bool {
			return menu.ID == in.MenuId
		})
		for _, menu := range *menus {
			// 同级菜单不能同名
			if exitMenu.ParentID == menu.ParentID && in.MenuName == menu.Name && in.MenuId != menu.ID {
				l.Logger.Errorf("AddOrUpdateMenu update same name menu(%d) in(%d)", menu, in)
				return packageBaseResponse(svcErr.SvcErrorTgBotSameName, svcErr.ErrorTgBotSameNameTxt), nil
			}
		}
		// 修改菜单
		resp, err = l.updateMenu(in)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu TgBotMenusDao.Update err companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		botInfo.UpdateBy = operatorInfo.User.Id
		botInfo.UpdateByAccount = operatorInfo.User.Account
		botInfo.UpdatedAt = time.Now().UnixMilli()
		err = l.svcCtx.DBOperator.TgBotTokensDao.Update(l.ctx, *botInfo)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu TgBotTokensDao.Update err companyId(%d) agentId(%d) err(%+v)", in.CompanyId, in.AgentId, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		// 失效 bot info 缓存（UpdatedAt/UpdateBy 已变更）
		if l.svcCtx.MenuCacheSync != nil {
			l.svcCtx.MenuCacheSync.InvalidateBotInfo(l.ctx, botInfo.BotToken)
		}

	}
	return resp, err
}

func (l *AddOrUpdateMenuLogic) addMenu(in *tgbot.AddOrUpdateMenuRequest, menus *[]model.TgBotMenu, botInfo *model.TgBotToken) (*tgbot.BaseResponse, error) {
	if checkResult := l.checkMenuText(in); checkResult == false {
		l.Logger.Errorf("AddOrUpdateMenu addMenu checkResult is false in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	sortOrder := int32(base.TgBotSortStart)
	sortBy := int32(base.TgBotSortStart)
	menusSlice := make([]int64, 0)
	if in.ParentId > 0 {
		parentMenu, err := l.svcCtx.DBOperator.TgBotMenusDao.FindOne(l.ctx, in.ParentId)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu addMenu TgBotMenusDao.FindOne err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		// 父级菜单不能是非子菜单类型
		if parentMenu.Type != base.MenuTypeSubMenu {
			l.Logger.Errorf("AddOrUpdateMenu addMenu parentMenu.Type is base.MenuTypeInformation in(%+v)", in)
			return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
		}
		// 父级菜单跟当前菜单不能都是子菜单类型
		if parentMenu.Type == base.MenuTypeSubMenu && in.Type == base.MenuTypeSubMenu {
			l.Logger.Errorf("AddOrUpdateMenu addMenu parentMenu.Type is base.MenuTypeSubMenu in(%+v)", in)
			return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
		}
		filteredMenus := make([]model.TgBotMenu, 0)
		for _, menu := range *menus {
			if menu.ParentID == in.ParentId {
				// 父级菜单跟当前菜单不能都是子菜单类型
				if menu.Type == base.MenuTypeSubMenu && in.Type == base.MenuTypeSubMenu {
					l.Logger.Errorf("AddOrUpdateMenu addMenu parentMenu.Type is base.MenuTypeSubMenu in(%+v)", in)
					return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
				}
				if menu.ParentID != 0 {
					filteredMenus = append(filteredMenus, menu)
				}
			}
		}
		*menus = filteredMenus
		menusSlice = parentMenu.Menus
	} else {
		filteredMenus := make([]model.TgBotMenu, 0)
		for _, menu := range *menus {
			if menu.ParentID == 0 {
				filteredMenus = append(filteredMenus, menu)
			}
		}
		*menus = filteredMenus
	}
	if len(*menus) >= base.MaximumNumberOfMenus {
		// 不能超过最大菜单数
		l.Logger.Errorf("AddOrUpdateMenu menu num err, menus(%+v)", menus)
		return packageBaseResponse(svcErr.SvcErrorMaxLimitCount, svcErr.ErrorMaxLimitCountTxt), nil
	}
	if len(*menus) > 0 {
		sortOrder = (*menus)[len(*menus)-1].SortOrder + 1
		sortBy = int32(len(*menus)) + 1
	}
	// 判断所有者类型
	ownerType := model.OwnerTypeCompany
	if in.AgentId > 0 {
		ownerType = model.OwnerTypeAgent
	}

	// 组装menu
	menu := &model.TgBotMenu{
		Name:      in.MenuName,
		ParentID:  in.ParentId,
		Type:      in.Type,
		SortOrder: sortOrder,
		SortBy:    sortBy,
		// 默认开启
		Enabled:   base.Switch_On,
		BotToken:  botInfo.BotToken,
		CompanyID: in.CompanyId,
		AgentID:   in.AgentId,
		BotID:     botInfo.ID,
		OwnerType: ownerType,
		Menus:     datatypes.JSONSlice[int64](menusSlice),
		CreateBy:  in.UserId,
		UpdateBy:  in.UserId,
	}

	// 创建菜单记录并直接获取ID
	menuID, err := l.svcCtx.DBOperator.TgBotMenusDao.Create(l.ctx, menu)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu addMenu TgBotMenusDao.Create err menu(%+v), err(%+v)", menu, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	// 设置内容
	menuContent := model.TgBotMenuContent{
		MenuID:             menuID,
		Content:            l.buildContentDetail(in),
		ExtraContent:       l.buildExtraContentDetail(in),
		PhoneConfigEnabled: in.PhoneConfigEnabled,
		Url:                in.Url,
		SubTitle:           l.buildTitleDetail(in),
		ContentType:        in.Type,
		CreateBy:           in.UserId,
		UpdateBy:           in.UserId,
	}
	err = l.svcCtx.DBOperator.TgBotMenuContentsDao.Create(l.ctx, menuContent)

	// 保存充值配置（菜单类型为充值时）
	if in.Type == base.MenuTypeTopup && len(in.RechargeConfigs) > 0 {
		l.saveRechargeConfigs(menuID, in, botInfo)
	}
	// 失效缓存：新增菜单 → 失效 item + parent children 索引 + all 索引
	if l.svcCtx.MenuCacheSync != nil {
		l.svcCtx.MenuCacheSync.InvalidateAfterAddOrUpdate(l.ctx, menuID, in.CompanyId, in.AgentId, in.ParentId, -1, true)
	}

	go l.recordOperationLog(nil, menu, nil, &menuContent, in.UserId, true)

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

func (l *AddOrUpdateMenuLogic) checkMenuText(in *tgbot.AddOrUpdateMenuRequest) bool {
	switch in.Type {
	case base.MenuTypeInformation:
		// 文本信息不能为空
		if in.Content == nil || len(in.Content) == 0 || in.Content[0].Text == "" {
			return false
		}
	case base.MenuTypeSubMenu:
		return true
	case base.MenuTypeWebLink:
		// 链接不能为空
		if in.Content == nil || len(in.Content) == 0 || in.Content[0].Url == "" {
			return false
		}
	case base.MenuTypeTopup:
		// 文本信息不能为空,充值配置不能为空
		if in.Content == nil || len(in.Content) == 0 || in.Content[0].Text == "" || len(in.RechargeConfigs) == 0 {
			return false
		}
	case base.MenuTypeWithdraw:
		// 文本信息不能为空
		if in.Content == nil || len(in.Content) == 0 || in.Content[0].Text == "" {
			return false
		}
	default:
		return false
	}
	return true
}

func (l *AddOrUpdateMenuLogic) updateMenu(in *tgbot.AddOrUpdateMenuRequest) (*tgbot.BaseResponse, error) {
	// 获取原始菜单值
	originalMenu, err := l.svcCtx.DBOperator.TgBotMenusDao.FindOne(l.ctx, in.MenuId)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu.updateMenu TgBotMenusDao.FindOne err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	// 获取原始菜单内容值
	originalContent, err := l.svcCtx.DBOperator.TgBotMenuContentsDao.FindOne(l.ctx, in.MenuId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		l.Logger.Errorf("AddOrUpdateMenu.updateMenu TgBotMenuContentsDao.FindOne err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	// 组装menu
	menu := model.TgBotMenu{
		ID:       in.MenuId,
		Name:     in.MenuName,
		ParentID: in.ParentId,
		Type:     in.Type,
		UpdateBy: in.UserId,
		BotID:    originalMenu.BotID,
	}

	err = l.svcCtx.DBOperator.TgBotMenusDao.Update(l.ctx, menu)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu updateMenu TgBotMenusDao.Create err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	// 修改内容
	tgBotMenuContentToUpdate := model.TgBotMenuContent{
		MenuID:             menu.ID,
		Content:            l.buildContentDetail(in),
		ExtraContent:       l.buildExtraContentDetail(in),
		PhoneConfigEnabled: in.PhoneConfigEnabled,
		Url:                in.Url,
		SubTitle:           l.buildTitleDetail(in),
		ContentType:        in.Type,
		UpdateBy:           in.UserId,
	}
	err = l.svcCtx.DBOperator.TgBotMenuContentsDao.UpdateByMenuID(l.ctx, tgBotMenuContentToUpdate)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu updateMenu TgBotMenuContentsDao.UpdateByMenuID err tgBotMenuContentToUpdate(%+v), err(%+v)", tgBotMenuContentToUpdate, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	if len(in.MenuLocations) > 0 {
		sonMenus := make([]model.TgBotMenu, len(in.MenuLocations))
		for _, v := range in.MenuLocations {
			sonMenus = append(sonMenus, model.TgBotMenu{
				ID:        v.MenuId,
				Enabled:   v.Enabled,
				SortOrder: v.Sorting,
				SortBy:    v.SortBy,
			})
		}
		// 更新排序、开关
		err = l.svcCtx.DBOperator.TgBotMenusDao.UpdateSortOrderAndEnabledAndSortByByID(l.ctx, sonMenus)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu UpdateByMenuID UpdateSortOrderAndEnabledAndSortByByID err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		// 排序/开关变化也需要失效相关 item 缓存
		if l.svcCtx.MenuCacheSync != nil {
			ids := make([]int64, 0, len(in.MenuLocations))
			for _, v := range in.MenuLocations {
				if v.MenuId > 0 {
					ids = append(ids, v.MenuId)
				}
			}
			l.svcCtx.MenuCacheSync.InvalidateMenuItems(l.ctx, ids)
		}
	}

	// 失效缓存：更新菜单 → 失效 item + 旧/新 parent 索引（若 parentId 改变）
	if l.svcCtx.MenuCacheSync != nil && originalMenu != nil {
		l.svcCtx.MenuCacheSync.InvalidateAfterAddOrUpdate(l.ctx, in.MenuId,
			originalMenu.CompanyID, originalMenu.AgentID, in.ParentId, originalMenu.ParentID, false)
	}

	// 更新充值配置（菜单类型为充值时）
	if in.Type == base.MenuTypeTopup {
		l.updateRechargeConfigs(menu.ID, in, originalMenu.BotID)
	}

	go l.recordOperationLog(originalMenu, &menu, originalContent, &tgBotMenuContentToUpdate, in.UserId, false)

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

// saveRechargeConfigs 保存充值配置
func (l *AddOrUpdateMenuLogic) saveRechargeConfigs(menuID int64, in *tgbot.AddOrUpdateMenuRequest, botInfo *model.TgBotToken) {
	configs := make([]model.TgBotRechargeConfig, 0, len(in.RechargeConfigs))
	for _, rc := range in.RechargeConfigs {
		configs = append(configs, model.TgBotRechargeConfig{
			MenuID:          menuID,
			BotID:           botInfo.ID,
			CompanyID:       in.CompanyId,
			WalletType:      rc.WalletType,
			ChannelType:     rc.ChannelType,
			DepositConfigID: rc.DepositConfigId,
			PayMode:         rc.PayMode,
			AliasName:       rc.AliasName,
			SortOrder:       rc.SortOrder,
			Status:          model.RechargeConfigStatusNormal,
			CreateBy:        in.UserId,
			OperatorID:      in.UserId,
		})
	}
	if len(configs) > 0 {
		err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.BatchCreate(l.ctx, configs)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu saveRechargeConfigs BatchCreate err menuID(%d) err(%+v)", menuID, err)
		}
	}
}

// updateRechargeConfigs 更新充值配置
func (l *AddOrUpdateMenuLogic) updateRechargeConfigs(menuID int64, in *tgbot.AddOrUpdateMenuRequest, botID int64) {
	// 先软删除该菜单下的所有旧配置
	err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.SoftDeleteByMenuID(l.ctx, menuID, in.UserId)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu updateRechargeConfigs SoftDeleteByMenuID err menuID(%d) err(%+v)", menuID, err)
	}

	// 批量创建新的配置
	if len(in.RechargeConfigs) > 0 {
		configs := make([]model.TgBotRechargeConfig, 0, len(in.RechargeConfigs))
		for _, rc := range in.RechargeConfigs {
			configs = append(configs, model.TgBotRechargeConfig{
				MenuID:          menuID,
				BotID:           botID,
				CompanyID:       in.CompanyId,
				WalletType:      rc.WalletType,
				ChannelType:     rc.ChannelType,
				DepositConfigID: rc.DepositConfigId,
				PayMode:         rc.PayMode,
				AliasName:       rc.AliasName,
				SortOrder:       rc.SortOrder,
				Status:          model.RechargeConfigStatusNormal,
				OperatorID:      in.UserId,
			})
		}
		err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.BatchCreate(l.ctx, configs)
		if err != nil {
			l.Logger.Errorf("AddOrUpdateMenu updateRechargeConfigs BatchCreate err menuID(%d) err(%+v)", menuID, err)
		}
	}
}

// deleteRechargeConfigs 删除充值配置
func (l *AddOrUpdateMenuLogic) deleteRechargeConfigs(menuID int64, operatorID int64) {
	err := l.svcCtx.DBOperator.TgBotRechargeCfgDao.SoftDeleteByMenuID(l.ctx, menuID, operatorID)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenu deleteRechargeConfigs SoftDeleteByMenuID err menuID(%d) err(%+v)", menuID, err)
	}
}

// buildContentDetail 构建菜单内容详情，处理WebLink类型的特殊逻辑
func (l *AddOrUpdateMenuLogic) buildContentDetail(in *tgbot.AddOrUpdateMenuRequest) datatypes.JSONSlice[model.ContentDetail] {
	content := datatypes.JSONSlice[model.ContentDetail]{}

	// 对于 WebLink 类型的菜单，找出第一个非空 URL
	var validUrl string
	if in.Type == base.MenuTypeWebLink {
		for _, contentDetail := range in.Content {
			if contentDetail.Url != "" {
				validUrl = contentDetail.Url
				break
			}
		}
	}

	for _, contentDetail := range in.Content {
		langType := base.CorrectLangType(contentDetail.LangType)
		detail := model.ContentDetail{
			LangType: langType,
			Text:     contentDetail.Text,
			Url:      contentDetail.Url,
		}

		// 当类型为 WebLink 时，统一使用有效的 URL
		if in.Type == base.MenuTypeWebLink {
			detail.Url = validUrl
		}

		content = append(content, detail)
	}

	return content
}

// buildTitleDetail 构建菜单多语言标题
func (l *AddOrUpdateMenuLogic) buildTitleDetail(in *tgbot.AddOrUpdateMenuRequest) datatypes.JSONSlice[model.TitleDetail] {
	title := datatypes.JSONSlice[model.TitleDetail]{}
	for _, t := range in.Title {
		title = append(title, model.TitleDetail{
			LangType: base.CorrectLangType(t.LangType),
			Text:     t.Text,
		})
	}
	return title
}

// buildExtraContentDetail 构建完成信息内容（提款菜单用）
func (l *AddOrUpdateMenuLogic) buildExtraContentDetail(in *tgbot.AddOrUpdateMenuRequest) datatypes.JSONSlice[model.ContentDetail] {
	content := datatypes.JSONSlice[model.ContentDetail]{}
	for _, c := range in.ExtraContent {
		langType := base.CorrectLangType(c.LangType)
		detail := model.ContentDetail{
			LangType: langType,
			Text:     c.Text,
			Url:      c.Url,
		}
		content = append(content, detail)
	}
	return content
}

func (l *AddOrUpdateMenuLogic) recordOperationLog(original, updated *model.TgBotMenu, originalContent, updatedContent *model.TgBotMenuContent, targetUserId int64, isCreate bool) {
	type BotRecord struct {
		Name       string
		ParentID   int64
		Type       int32
		SortOrder  int32
		SortBy     int32
		Enabled    int32
		BotContent []model.ContentDetail
	}

	originalRecord := BotRecord{}
	if original != nil {
		originalRecord.Name = original.Name
		originalRecord.ParentID = original.ParentID
		originalRecord.Type = original.Type
		originalRecord.SortOrder = original.SortOrder
		originalRecord.SortBy = original.SortBy
		originalRecord.Enabled = original.Enabled

	}
	if originalContent != nil {
		originalRecord.BotContent = originalContent.Content
	}
	updatedRecord := BotRecord{}

	if updated != nil {
		updatedRecord.Name = updated.Name
		updatedRecord.ParentID = updated.ParentID
		updatedRecord.Type = updated.Type
		updatedRecord.SortOrder = updated.SortOrder
		updatedRecord.SortBy = updated.SortBy
		updatedRecord.Enabled = updated.Enabled
	}
	if updatedContent != nil {
		updatedRecord.BotContent = updatedContent.Content
	}

	originalJson, _ := json.Marshal(originalRecord)
	updatedJson, _ := json.Marshal(updatedRecord)

	// 获取前后差异, 根据日志重要性, 选择是否处理error
	ori, udt, _ := FetchModelDiff(originalRecord, updatedRecord)

	actionType := int32(opsLog.ActionType_UPDATE)
	actionContent := "更新菜单"
	if isCreate {
		actionContent = "创建菜单"
		actionType = int32(opsLog.ActionType_ADD)
	}

	// 记录操作日志
	params := &mqLogic.LogInfoParams{
		Ctx:               l.ctx,
		Bk:                l.svcCtx.Kafka,
		FirstModule:       int32(opsLog.FirstModule_OPERATION),
		SecondModule:      "飞机营销设置",
		ActionType:        actionType,
		ActionContent:     actionContent,
		OriginJson:        ori,
		UpdatedJson:       udt,
		CrrRpcApi:         "tgbot.AddOrUpdateMenu",
		DownStreamRpcApis: nil,
		OpsLogInfoExtra:   mqMsg.OpsLogInfoExtra{CompleteOriginal: originalJson, CompleteUpdated: updatedJson},
	}

	err := mqLogic.NewLogInfo(params).RecordOperationLog(targetUserId)
	if err != nil {
		l.Logger.Errorf("AddOrUpdateMenuLogic.AddOrUpdateMenu.RecordOperationLog err(%+v)", err)
	}
}
