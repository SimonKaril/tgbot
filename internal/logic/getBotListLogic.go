package logic

import (
	"context"
	"fmt"
	"time"

	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBotListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBotListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBotListLogic {
	return &GetBotListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取bot list
func (l *GetBotListLogic) GetBotList(in *tgbot.GetBotListRequest) (*tgbot.GetBotListResponse, error) {
	// 参数校验
	if in.CompanyId == 0 {
		l.Logger.Errorf("GetBotList param err, companyId is required, in(%+v)", in)
		return &tgbot.GetBotListResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}

	// 解析时间参数
	var startTime, endTime int64
	if in.StartTime != "" && in.EndTime != "" {
		startTimeParsed, err := time.Parse("2006-01-02 15:04:05", in.StartTime)
		if err != nil {
			l.Logger.Errorf("GetBotList parse startTime err, in(%+v), err(%+v)", in, err)
			return &tgbot.GetBotListResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
			}, nil
		}
		endTimeParsed, err := time.Parse("2006-01-02 15:04:05", in.EndTime)
		if err != nil {
			l.Logger.Errorf("GetBotList parse endTime err, in(%+v), err(%+v)", in, err)
			return &tgbot.GetBotListResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
			}, nil
		}
		startTime = startTimeParsed.UnixMilli()
		endTime = endTimeParsed.UnixMilli()
	}

	// 设置默认分页参数
	page := in.Page
	if page < 1 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 调用 DAO 层搜索
	botList, total, err := l.svcCtx.DBOperator.TgBotTokensDao.SearchBotList(
		l.ctx,
		in.CompanyId,
		in.AgentId,
		in.Status,
		in.BotTag, // BotTag 映射为 BotType
		in.DefLang,
		startTime,
		endTime,
		in.SearchTimeType,
		page,
		pageSize,
	)
	if err != nil {
		l.Logger.Errorf("GetBotList SearchBotList err, in(%+v), err(%+v)", in, err)
		return &tgbot.GetBotListResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}

	// 组装响应数据
	list := make([]*tgbot.GetBotListInfo, 0, len(botList))
	for _, bot := range botList {
		updateTime := time.UnixMilli(bot.UpdatedAt).Format("2006-01-02 15:04:05")

		// 转换 BotType 为字符串标签
		botTag := l.getBotTypeTag(int32(bot.BotType))

		item := &tgbot.GetBotListInfo{
			Status:     bot.Status,
			BotName:    bot.BotName,
			BotTag:     botTag,
			DefLang:    bot.DefLang,
			UpdateTime: updateTime,
			Des:        bot.Description,
			// CompanyName 和 AgentName 需要关联查询其他表获取，暂时留空
			// OperatorName 需要关联用户表通过 bot.OperatorID 获取，暂时留空
			CompanyName:  "",
			AgentName:    "",
			OperatorName: "",
		}
		list = append(list, item)
	}

	return &tgbot.GetBotListResponse{
		BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		List:         list,
		Total:        total,
	}, nil
}

// getBotTypeTag 将 BotType 转换为字符串标签
func (l *GetBotListLogic) getBotTypeTag(botType int32) string {
	switch botType {
	case 1:
		return "公告"
	case 2:
		return "客服"
	case 99:
		return "其他"
	default:
		return fmt.Sprintf("未知(%d)", botType)
	}
}
