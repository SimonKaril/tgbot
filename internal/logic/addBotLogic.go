package logic

import (
	"bytes"
	"context"
	"encoding/json"

	"git.168tzi.com/cash/common/protocol/users"

	"git.168tzi.com/cash/common/mq/mqLogic"
	"git.168tzi.com/cash/common/mq/mqMsg"
	"git.168tzi.com/cash/common/protocol/opsLog"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/workflows"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"gorm.io/datatypes"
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
	if in.UserId == 0 || in.BotToken == "" || in.CompanyId == 0 || in.DefLang == "" || in.WelSwitch == 0 || in.MenuSwitch == 0 {
		l.Logger.Errorf("AddBot param err in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}
	if in.IsAdd == base.IsUpdate && in.BotId == 0 {
		l.Logger.Errorf("AddBot botId is required when isAdd is 2 in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt), nil
	}

	if in.AgentId < 0 {
		in.AgentId = 0
	}

	if (in.BotTag == base.BotTagAnnouncement || in.BotTag == base.BotTagCustomerService) && (in.IsAdd == 1) {
		botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotType(l.ctx, in.CompanyId, in.AgentId, int32(in.BotTag))
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			l.Logger.Errorf("AddBot FindByCompanyIDAndAgentIDAndBotType err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		if botInfo != nil && botInfo.ID > 0 {
			l.Logger.Errorf("AddBot bot exist in(%+v)", in)
			errCode := svcErr.SvcErrorTgBotCompanyHaveBot
			errMsg := svcErr.ErrorSvcErrorTgBotCompanyHaveBotTxt
			if in.AgentId > 0 {
				errCode = svcErr.SvcErrorTgBotAgentHaveBot
				errMsg = svcErr.ErrorSvcErrorTgBotAgentHaveBotTxt
			}

			return packageBaseResponse(int32(errCode), errMsg), nil
		}
	}

	// 检查MenuLocations是否符合要求
	if in.MenuLocations != nil && len(in.MenuLocations) > 0 {
		if err := CheckMenuLocationsSequence(in.MenuLocations); err != nil {
			l.Logger.Errorf("AddBot MenuLocations validation failed: %v", err)
			return packageBaseResponse(svcErr.SvcErrorTgBotMenuWrongOrder, svcErr.ErrorTgBotMenuWrongOrderTxt), nil
		}
	}

	existBot, ok := l.svcCtx.BotManager.GetBot(l.ctx, in.BotToken)
	// 已存在、并且公司id不一样不允许添加
	if ok && (existBot.GetCompanyID() != in.CompanyId || existBot.GetAgentID() != in.AgentId) {
		l.Logger.Errorf("AddBot bot exist in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorTgBotSameToken, svcErr.ErrorSvcErrorTgBotSameTokenTxt), nil
	}

	userInfo, err := l.svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.UserId})
	if err != nil || userInfo == nil {
		logx.WithContext(l.ctx).Errorf("AddBot userRegisterAndLogin get user info err: %+v", err)
		return packageBaseResponse(svcErr.SvcErrorRpcService, svcErr.ErrorRpcServiceTxt), nil
	}

	// 先判断是否存在（根据 agentID 判断查询公司还是代理）
	botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndToken(l.ctx, in.CompanyId, in.AgentId, in.BotToken)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		l.Logger.Errorf("AddBot FindByCompanyIDAndAgentIDAndBotType err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	if in.BotToken != "" {
		existBotInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByToken(l.ctx, in.BotToken)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			l.Logger.Errorf("AddBot FindByToken err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		if existBotInfo != nil && existBotInfo.ID > 0 && existBotInfo.AgentID != in.AgentId {
			l.Logger.Errorf("AddBot bot exist in(%+v)", in)
			return packageBaseResponse(svcErr.SvcErrorTgbotAlreadyBind, svcErr.ErrorTgbotAlreadyBindTxt), nil
		}
	}

	if botInfo.ID > 0 && (in.IsAdd == 1) {
		l.Logger.Errorf("AddBot bot exist in(%+v)", in)
		var (
			errCode = svcErr.SvcErrorTgBotCompanyHaveBot
			errMsg  = svcErr.ErrorSvcErrorTgBotCompanyHaveBotTxt
		)
		if in.AgentId > 0 {
			errCode = svcErr.SvcErrorTgBotAgentHaveBot
			errMsg = svcErr.ErrorSvcErrorTgBotAgentHaveBotTxt
		}
		return packageBaseResponse(int32(errCode), errMsg), nil
	}

	if in.IsAdd == base.IsUpdate {
		botInfo, err = l.svcCtx.DBOperator.TgBotTokensDao.FindByCompanyIDAndAgentIDAndBotId(l.ctx, in.CompanyId, in.AgentId, in.BotId)
		if err != nil {
			l.Logger.Errorf("AddBot FindByCompanyIDAndAgentIDAndBotId err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
		if botInfo == nil {
			l.Logger.Errorf("AddBot bot not found in(%+v)", in)
			return packageBaseResponse(svcErr.SvcErrorNoRecord, svcErr.ErrorNoRecordTxt), nil
		}
	}

	isCreate := false
	// 已存在则修改
	if botInfo.BotToken == "" && botInfo.CompanyID == 0 {
		l.Logger.Errorf("AddBot FindByCompanyIDAndAgentIDAndBotType bot exited in(%+v)", in)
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
		// 创建
		result, createErr := l.createBot(in, botInfo, botName, userInfo.User.Account, isCreate)
		if createErr != nil {
			return result, nil
		}
	} else {
		result, updateErr := l.updateBot(in, botInfo, botName, userInfo.User.Account, isCreate)
		if updateErr != nil {
			return result, nil
		}
		updateErr = l.svcCtx.DBOperator.TgBotMenusDao.UpdateBotTokenByCompanyId(l.ctx, in.CompanyId, in.BotToken, in.UserId)
		if updateErr != nil {
			l.Logger.Errorf("AddBot UpdateBotTokenByCompanyId err in(%+v), err(%+v)", in, err)
		}
	}

	if in.MenuLocations != nil && len(in.MenuLocations) > 0 {
		responseMenus, err := l.svcCtx.DBOperator.TgBotMenusDao.FindByCompanyIdAndAgentId(l.ctx, in.CompanyId, in.AgentId)
		if err != nil {
			l.Logger.Errorf("AddBot FindByCompanyIdAndAgentId err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}

		// 传了菜单需要修改
		updateMenusIds := make([]int64, 0, len(in.MenuLocations))
		menus := make([]model.TgBotMenu, 0, len(in.MenuLocations))
		for _, v := range in.MenuLocations {
			menus = append(menus, model.TgBotMenu{
				ID:        v.MenuId,
				Enabled:   v.Enabled,
				SortOrder: v.Sorting,
				SortBy:    v.SortBy,
			})

			updateMenusIds = append(updateMenusIds, v.MenuId)
		}

		containMenus := lo.Filter(*responseMenus, func(item model.TgBotMenu, _ int) bool {
			return lo.Contains(updateMenusIds, item.ID)
		})
		originMenus := lo.Map(containMenus, func(item model.TgBotMenu, _ int) model.TgBotMenu {
			return model.TgBotMenu{
				ID:        item.ID,
				Enabled:   item.Enabled,
				SortOrder: item.SortOrder,
				SortBy:    item.SortBy,
			}
		})
		// 更新排序、开关
		err = l.svcCtx.DBOperator.TgBotMenusDao.UpdateSortOrderAndEnabledAndSortByByID(l.ctx, menus)
		if err != nil {
			l.Logger.Errorf("AddBot UpdateSortOrderAndEnabledAndSortByByID err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}

		// 失效菜单缓存：sort_order/sort_by/enabled
		if l.svcCtx.MenuCacheSync != nil {
			l.svcCtx.MenuCacheSync.InvalidateMenuItems(l.ctx, updateMenusIds)
		}

		go l.recordOperationLogMenus(&originMenus, &menus, in.UserId, false)
	}

	if in.PushConfig != nil {
		resp, _ := l.createPushbotInfo(in, isCreate)
		return resp, nil
	}

	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

// 创建bot
func (l *AddBotLogic) createBot(in *tgbot.AddBotRequest, botInfo *model.TgBotToken, botName, updateByAccount string, isCreate bool) (*tgbot.BaseResponse, error) {
	// 判断所有者类型
	ownerType := model.OwnerTypeCompany
	if in.AgentId > 0 {
		ownerType = model.OwnerTypeAgent
	}

	botType := model.BotTypeCustomerService
	if in.BotTag > 0 {
		botType = model.BotType(in.BotTag)
	}

	newBotToken := model.TgBotToken{
		CompanyID:       in.CompanyId,
		AgentID:         in.AgentId,
		OwnerType:       ownerType,
		BotName:         botName,
		BotToken:        in.BotToken,
		Description:     in.Des,
		DefLang:         in.DefLang,
		WelcomeSwitch:   in.WelSwitch,
		MainMenuSwitch:  in.MenuSwitch,
		WelcomeContent:  l.toSlice(in.WelcCont),
		Status:          base.Switch_On,
		CreateBy:        in.UserId,
		UpdateBy:        in.UserId,
		BotType:         botType,
		UpdateByAccount: updateByAccount,
	}
	err := l.svcCtx.DBOperator.TgBotTokensDao.Create(l.ctx, newBotToken)
	if err != nil {
		l.Logger.Errorf("AddBot Create err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	// 失效 bot info 缓存（覆盖旧的"不存在"哨兵）
	if l.svcCtx.MenuCacheSync != nil {
		l.svcCtx.MenuCacheSync.InvalidateBotInfo(l.ctx, in.BotToken)
	}

	// 启动bot
	if err = l.svcCtx.BotManager.CreateToken(l.ctx, in.CompanyId, in.AgentId, in.BotToken, in.Des); err != nil {
		l.Logger.Errorf("AddBot CreateToken err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	go l.recordOperationLog(botInfo, &newBotToken, in.UserId, isCreate)
	return nil, nil
}

func (l *AddBotLogic) updateBot(in *tgbot.AddBotRequest, botInfo *model.TgBotToken, botName, updateByAccount string, isCreate bool) (*tgbot.BaseResponse, error) {
	// 判断所有者类型
	ownerType := model.OwnerTypeCompany
	if in.AgentId > 0 {
		ownerType = model.OwnerTypeAgent
	}

	tgBotTokenToUpdate := model.TgBotToken{
		ID:              botInfo.ID,
		CompanyID:       in.CompanyId,
		AgentID:         in.AgentId,
		OwnerType:       ownerType,
		BotName:         botName,
		BotToken:        in.BotToken,
		Description:     in.Des,
		DefLang:         in.DefLang,
		WelcomeSwitch:   in.WelSwitch,
		MainMenuSwitch:  in.MenuSwitch,
		WelcomeContent:  l.toSlice(in.WelcCont),
		Status:          base.Switch_On,
		UpdateBy:        in.UserId,
		UpdateByAccount: updateByAccount,
	}

	err := l.svcCtx.DBOperator.TgBotTokensDao.Update(l.ctx, tgBotTokenToUpdate)
	if err != nil {
		l.Logger.Errorf("AddBot Update err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	// 失效 bot info 缓存：含旧 token + 新 token（token 可能被替换）
	if l.svcCtx.MenuCacheSync != nil {
		l.svcCtx.MenuCacheSync.InvalidateBotInfos(l.ctx, []string{botInfo.BotToken, in.BotToken})
	}

	if botInfo.BotToken != in.BotToken {
		// token有修改需重启
		if err = l.svcCtx.BotManager.UpdateToken(l.ctx, in.CompanyId, in.AgentId, botInfo.BotToken, in.BotToken, in.Des); err != nil {
			l.Logger.Errorf("AddBot UpdateToken err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	}

	//修复缺失的bot名称
	if tgBotTokenToUpdate.BotName == "" {
		tgBotTokenToUpdate.BotName = botInfo.BotName
	}
	go l.recordOperationLog(botInfo, &tgBotTokenToUpdate, in.UserId, isCreate)

	if err = l.svcCtx.BotManager.UpdateDes(l.ctx, in.BotToken, in.Des); err != nil {
		l.Logger.Errorf("AddBot UpdateDes err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
	}

	return nil, nil
}

func (l *AddBotLogic) createPushbotInfo(in *tgbot.AddBotRequest, isCreate bool) (*tgbot.BaseResponse, error) {
	if in.PushConfig == nil {
		return nil, nil
	}

	botInfo, err := l.svcCtx.DBOperator.TgBotTokensDao.FindByToken(l.ctx, in.BotToken)
	if err != nil {
		l.Logger.Errorf("AddBot createPushbotInfo FindByBotToken err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}
	if botInfo == nil {
		l.Logger.Errorf("AddBot createPushbotInfo botInfo not found in(%+v)", in)
		return packageBaseResponse(svcErr.SvcErrorNoRecord, svcErr.ErrorNoRecordTxt), nil
	}

	pushExtraOld, err := l.svcCtx.DBOperator.TgBotPushExtraDao.FindByBotID(l.ctx, botInfo.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		l.Logger.Errorf("AddBot createPushbotInfo FindByBotID err in(%+v), err(%+v)", in, err)
		return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
	}

	pushContentData := make([]*model.TgBotPushContent, 0)
	for _, item := range in.PushConfig.Categories {
		for _, content := range item.Contents {
			pushContentData = append(pushContentData, &model.TgBotPushContent{
				Category:          item.CategoryType,
				CategoryName:      item.Title,
				CategorySortOrder: item.Sort,
				Title:             content.Title,
				TitleSortOrder:    content.Sort,
				Status:            content.Status,
			})
		}
	}
	pushExtra := model.TgBotPushExtra{
		BotID:           botInfo.ID,
		ReceiverType:    base.ReceiverTypeTgAccount,
		ReceiverIDs:     datatypes.JSONSlice[string](in.PushConfig.Receivers),
		ContentType:     base.ContentTypeText,
		PushContent:     datatypes.NewJSONType(pushContentData),
		PushCycle:       in.PushConfig.PushCycle,
		PublishTimeZone: in.PushConfig.PushTimezone,
		PublishTime:     in.PushConfig.PushTime,
	}

	if isCreate {
		err = l.svcCtx.DBOperator.TgBotPushExtraDao.Create(l.ctx, pushExtra)
		if err != nil {
			l.Logger.Errorf("AddBot CreatePushbotInfo err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
	} else {
		err = l.svcCtx.DBOperator.TgBotPushExtraDao.Update(l.ctx, &pushExtra)
		if err != nil {
			l.Logger.Errorf("AddBot UpdatePushbotInfo err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt), nil
		}
	}

	if in.PushConfig.PushCycle == base.PushCycleHour {
		err = workflows.CreateIntervalSchedule(int(in.PushConfig.PushTime), in.PushConfig.PushTimezone)
		if err != nil {
			l.Logger.Errorf("AddBot CreatePushbotInfo CreateIntervalSchedule err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	} else {
		err = workflows.CreateDailySchedule(int(in.PushConfig.PushTime), in.PushConfig.PushTimezone)
		if err != nil {
			l.Logger.Errorf("AddBot CreatePushbotInfo CreateDailySchedule err in(%+v), err(%+v)", in, err)
			return packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt), nil
		}
	}

	go l.recordOperationLogPushExtra(pushExtraOld, &pushExtra, in.UserId, isCreate)
	return packageBaseResponse(svcErr.Success, svcErr.SuccessTxt), nil
}

func (l *AddBotLogic) toSlice(ptrSlice []*tgbot.ContentDetail) []model.ContentDetail {
	res := make([]model.ContentDetail, len(ptrSlice))
	for i, v := range ptrSlice {
		langType := base.CorrectLangType(v.LangType)
		res[i] = model.ContentDetail{
			LangType: langType,
			Text:     v.Text,
			Url:      v.Url,
			ImageUrl: v.ImageUrl,
		}
	}
	return res
}

func (l *AddBotLogic) recordOperationLog(original, updated *model.TgBotToken, targetUserId int64, isCreate bool) {
	originalJson, _ := json.Marshal(original)
	updatedJson, _ := json.Marshal(updated)

	// 获取前后差异, 根据日志重要性, 选择是否处理error
	ori, udt, _ := FetchModelDiff(original, updated)
	if bytes.Equal(ori, udt) {
		l.Logger.Infof("AddBotLogic.AddBot.RecordOperationLog ori(%+v), udt(%+v)", string(ori), string(udt))
		return
	}

	actionType := int32(opsLog.ActionType_UPDATE)
	actionContent := "更新Bot"
	if isCreate {
		actionContent = "创建Bot"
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
		CrrRpcApi:         "tgbot.AddBot",
		DownStreamRpcApis: nil,
		OpsLogInfoExtra:   mqMsg.OpsLogInfoExtra{CompleteOriginal: originalJson, CompleteUpdated: updatedJson},
	}
	logx.WithContext(l.ctx).Errorf("AddBotLogic.AddBot.RecordOperationLog ori(%+v), udt(%+v)", string(ori), string(udt))

	err := mqLogic.NewLogInfo(params).RecordOperationLog(targetUserId)
	if err != nil {
		l.Logger.Errorf("AddBotLogic.AddBot.RecordOperationLog err(%+v)", err)
	}
}

func (l *AddBotLogic) recordOperationLogMenus(original, updated *[]model.TgBotMenu, targetUserId int64, isCreate bool) {
	originalJson, _ := json.Marshal(original)
	updatedJson, _ := json.Marshal(updated)

	ori, udt, _ := FetchModelDiff(original, updated)

	actionType := int32(opsLog.ActionType_UPDATE)
	actionContent := "更新菜单"
	if isCreate {
		actionContent = "创建菜单"
		actionType = int32(opsLog.ActionType_ADD)
	}

	params := &mqLogic.LogInfoParams{
		Ctx:               l.ctx,
		Bk:                l.svcCtx.Kafka,
		FirstModule:       int32(opsLog.FirstModule_OPERATION),
		SecondModule:      "飞机营销设置",
		ActionType:        actionType,
		ActionContent:     actionContent,
		OriginJson:        ori,
		UpdatedJson:       udt,
		CrrRpcApi:         "tgbot.AddBot",
		DownStreamRpcApis: nil,
		OpsLogInfoExtra:   mqMsg.OpsLogInfoExtra{CompleteOriginal: originalJson, CompleteUpdated: updatedJson},
	}

	err := mqLogic.NewLogInfo(params).RecordOperationLog(targetUserId)
	if err != nil {
		l.Logger.Errorf("AddBotLogic.AddBot.RecordOperationLog err(%+v)", err)
	}
}

func (l *AddBotLogic) recordOperationLogPushExtra(original, updated *model.TgBotPushExtra, targetUserId int64, isCreate bool) {
	originalJson, _ := json.Marshal(original)
	updatedJson, _ := json.Marshal(updated)
	ori, udt, _ := FetchModelDiff(original, updated)
	oldList := original.PushContent.Data()
	newList := updated.PushContent.Data()

	diffs := DiffPushContent(oldList, newList)
	jsonDiffOld, _ := json.Marshal(diffs.Old)
	jsonDiffNew, _ := json.Marshal(diffs.New)
	if bytes.Equal(jsonDiffOld, jsonDiffNew) && bytes.Equal(ori, udt) {
		l.Logger.Infof("AddBotLogic.AddBot.RecordOperationLogPushExtra ori(%+v), udt(%+v)", string(jsonDiffOld), string(jsonDiffNew))
		return
	}
	mergedJson, _ := mergeFromJSONBytes(ori, jsonDiffOld)
	mergedJsonNew, _ := mergeFromJSONBytes(udt, jsonDiffNew)
	if bytes.Equal(mergedJson, mergedJsonNew) {
		l.Logger.Infof("AddBotLogic.AddBot.RecordOperationLogPushExtra no change")
		return
	}

	actionType := int32(opsLog.ActionType_UPDATE)
	actionContent := "更新推送配置"
	if isCreate {
		actionContent = "创建推送配置"
		actionType = int32(opsLog.ActionType_ADD)
	}

	params := &mqLogic.LogInfoParams{
		Ctx:               l.ctx,
		Bk:                l.svcCtx.Kafka,
		FirstModule:       int32(opsLog.FirstModule_OPERATION),
		SecondModule:      "飞机营销设置",
		ActionType:        actionType,
		ActionContent:     actionContent,
		OriginJson:        mergedJson,
		UpdatedJson:       mergedJsonNew,
		CrrRpcApi:         "tgbot.AddBot",
		DownStreamRpcApis: nil,
		OpsLogInfoExtra:   mqMsg.OpsLogInfoExtra{CompleteOriginal: originalJson, CompleteUpdated: updatedJson},
	}

	err := mqLogic.NewLogInfo(params).RecordOperationLog(targetUserId)
	if err != nil {
		l.Logger.Errorf("AddBotLogic.AddBot.RecordOperationLogPushExtra err(%+v)", err)
	}
}

func mergeFromJSONBytes(a, b []byte) ([]byte, error) {
	var m1 map[string]any
	var m2 map[string]any

	json.Unmarshal(a, &m1)
	json.Unmarshal(b, &m2)

	mergeMap(m1, m2)

	return json.Marshal(m1)
}

func mergeMap(dst, src map[string]any) {
	for k, v := range src {

		if vMap, ok := v.(map[string]any); ok {

			if dstMap, ok := dst[k].(map[string]any); ok {
				mergeMap(dstMap, vMap)
				continue
			}
		}

		dst[k] = v
	}
}
