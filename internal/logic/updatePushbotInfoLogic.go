package logic

import (
	"context"
	"errors"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/dao/model"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"git.168tzi.com/cash/tgbot/workflows"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePushbotInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdatePushbotInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePushbotInfoLogic {
	return &UpdatePushbotInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 更新推送机器人
func (l *UpdatePushbotInfoLogic) UpdatePushbotInfo(in *tgbot.UpdatePushConfigRequest) (*tgbot.UpdatePushConfigResponse, error) {
	if err := l.validateRequest(in); err != nil {
		l.Logger.Errorw("validateRequest error", logx.Field("error", err))
		return &tgbot.UpdatePushConfigResponse{
			BaseResp: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}

	_, err := l.svcCtx.DBOperator.TgBotPushExtraDao.FindByBotID(l.ctx, in.BotId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		l.Logger.Errorw("UpdatePushbotInfo FindByBotID error", logx.Field("error", err))
		return &tgbot.UpdatePushConfigResponse{
			BaseResp: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &tgbot.UpdatePushConfigResponse{
			BaseResp: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		}, nil
	}

	updatedPushExtra := model.TgBotPushExtra{}
	pushContentData := make([]*model.TgBotPushContent, 0)
	for _, item := range in.Config.Categories {
		updatedPushExtra.BotID = in.BotId
		updatedPushExtra.ReceiverType = base.ReceiverTypeTgAccount
		updatedPushExtra.ReceiverIDs = datatypes.JSONSlice[string](in.Config.Receivers)
		updatedPushExtra.ContentType = base.ContentTypeText
		updatedPushExtra.PushCycle = in.Config.PushCycle
		updatedPushExtra.PublishTimeZone = in.Config.PushTimezone
		updatedPushExtra.PublishTime = in.Config.PushTime

		for _, content := range item.Contents {
			pushContentData = append(pushContentData, &model.TgBotPushContent{
				Category:          item.CategoryType,
				CategoryName:      item.Title,
				CategorySortOrder: item.Sort,
				Title:             content.Title,
				Status:            content.Status,
				TitleSortOrder:    content.Sort,
			})
		}
	}
	updatedPushExtra.PushContent = datatypes.NewJSONType(pushContentData)
	err = l.svcCtx.DBOperator.TgBotPushExtraDao.Update(l.ctx, &updatedPushExtra)
	if err != nil {
		l.Logger.Errorf("UpdatePushbotInfo TgBotPushExtraDao.Update failed to update xbot companyId(%d) err(%+v)", in.BotId, err)
		return &tgbot.UpdatePushConfigResponse{
			BaseResp: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}

	logx.WithContext(l.ctx).Errorf("update pushbot info: %+v", updatedPushExtra)
	err = l.createSchedule(in.Config.PushCycle, in.Config.PushTime, in.Config.PushTimezone)
	if err != nil {
		l.Logger.Errorf("UpdatePushbotInfo createSchedule err in(%+v), err(%+v)", in, err)
		return &tgbot.UpdatePushConfigResponse{
			BaseResp: packageBaseResponse(svcErr.SvcErrorSystem, svcErr.ErrorSystemTxt),
		}, nil
	}

	return &tgbot.UpdatePushConfigResponse{
		BaseResp: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
	}, nil
}

func (l *UpdatePushbotInfoLogic) createSchedule(pushCycle int32, pushTime int32, pushTimezone string) error {
	logx.WithContext(l.ctx).Errorf("create schedule: pushCycle(%d), pushTime(%d), pushTimezone(%s)", pushCycle, pushTime, pushTimezone)
	if pushCycle == base.PushCycleHour {
		return workflows.CreateIntervalSchedule(int(pushTime))
	} else {
		return workflows.CreateDailySchedule(int(pushTime), pushTimezone)
	}
}

func (l *UpdatePushbotInfoLogic) validateRequest(in *tgbot.UpdatePushConfigRequest) error {
	if in.BotId == 0 {
		return errors.New("botId is required")
	}
	if in.Config == nil {
		return errors.New("config is required")
	}
	return nil
}
