package logic

import (
	"context"
	"time"

	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/samber/lo"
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
	logx.WithContext(l.ctx).Infof("GetBotList param: %+v", in)

	userInfo, err := l.svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.UserId})
	if err != nil || userInfo == nil {
		logx.WithContext(l.ctx).Errorf("GetBotList userRegisterAndLogin get user info err: %+v", err)
		return nil, err
	}

	companyInfo, err := l.svcCtx.RpcCli.GetUserRpcClient().GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.CompanyId})
	if err != nil || companyInfo == nil {
		logx.WithContext(l.ctx).Errorf("GetBotList userRegisterAndLogin get company info err: %+v", err)
		return nil, err
	}
	if in.SearchTimeType == 0 {
		in.SearchTimeType = 2
	}

	// 解析时间参数
	startTime, endTime, err := timeParseByTimezone(in.StartTime, in.EndTime, companyInfo.CompanyExtra.Timezone)
	if err != nil {
		l.Logger.Errorf("GetBotList timeParseByTimezone err, in(%+v), err(%+v)", in, err)
		return &tgbot.GetBotListResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
		}, nil
	}
	logx.WithContext(l.ctx).Infof("GetBotList time conversion: timezone(%s), startTime(%s->%d), endTime(%s->%d)",
		companyInfo.CompanyExtra.Timezone, in.StartTime, startTime, in.EndTime, endTime)

	// 设置默认分页参数
	page, pageSize := defaultPagination(in.Page, in.PageSize)

	// 获取代理ID列表
	agentIDs, err := l.getAgentIDs(in.UserId, in.AgentId, users.UserType(userInfo.User.UserType))
	if err != nil {
		l.Logger.Errorf("GetBotList getAgentIDs err, in(%+v), err(%+v)", in, err)
		return &tgbot.GetBotListResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorMysqlTxt),
		}, nil
	}

	// 调用 DAO 层搜索
	botList, total, err := l.svcCtx.DBOperator.TgBotTokensDao.SearchBotList(
		l.ctx,
		users.UserType(userInfo.User.UserType),
		in.CompanyId,
		in.UserId,
		agentIDs,
		in.Status,
		in.BotTag, // BotTag 映射为 BotType
		in.DefLang,
		in.OperatorName,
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

	// 收集所有需要查询的用户ID（companyId和agentId）避免重复
	userIDSet := make(map[int64]bool)
	for _, bot := range botList {
		if bot.CompanyID > 0 {
			userIDSet[bot.CompanyID] = true
		}
		if bot.AgentID > 0 {
			userIDSet[bot.AgentID] = true
		}
		if bot.UpdateBy > 0 {
			userIDSet[bot.UpdateBy] = true
		}
	}

	userIDs := lo.MapToSlice(userIDSet, func(key int64, value bool) int64 {
		return key
	})

	// 调用users服务获取用户信息
	userInfoMap := make(map[int64]*users.User)
	if len(userIDs) > 0 {
		userResp, err := l.svcCtx.RpcCli.GetUserRpcClient().ListUser(l.ctx, &users.ListUserRequest{
			UserId: userIDs,
		})
		if err != nil || userResp.BaseResp.Code != svcErr.Success {
			l.Logger.Errorf("GetBotList ListUser err, userIDs(%+v), err(%+v)", userIDs, err)
			return &tgbot.GetBotListResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorMysql, svcErr.ErrorNoRecordTxt),
			}, nil
		} else {
			// 构建用户ID到用户信息的映射
			for _, user := range userResp.UserList {
				if user != nil {
					userInfoMap[user.Id] = user
				}
			}
		}
	}
	logx.WithContext(l.ctx).Infof("GetBotList userInfoMap: %+v", userInfoMap)

	// 组装响应数据
	list := make([]*tgbot.GetBotListInfo, 0, len(botList))
	for _, bot := range botList {
		var updateTime string
		if companyInfo.CompanyExtra != nil && companyInfo.CompanyExtra.Timezone != "" {
			// 解析公司时区
			loc, err := time.LoadLocation(companyInfo.CompanyExtra.Timezone)
			if err != nil {
				// 如果时区解析失败，使用默认UTC时区
				updateTime = time.UnixMilli(bot.UpdatedAt).Format("2006-01-02 15:04:05")
			} else {
				// 应用公司时区偏移
				updateTime = time.UnixMilli(bot.UpdatedAt).In(loc).Format("2006-01-02 15:04:05")
			}
		}

		// 获取公司名称和代理名称
		var companyName, agentName, updateByName string
		if companyUser, ok := userInfoMap[bot.CompanyID]; ok {
			companyName = companyUser.Account
		}
		if agentUser, ok := userInfoMap[bot.AgentID]; ok {
			agentName = agentUser.Account
		}
		if updateBy, ok := userInfoMap[bot.UpdateBy]; ok {
			logx.WithContext(l.ctx).Infof("GetBotList updateBy(%+v) userInfo(%+v)", updateBy, userInfo)
			updateByName = updateBy.Account
			updateByUserId := updateBy.Id
			if updateBy.MasterId > 0 {
				updateByUserId = updateBy.MasterId
			}
			// 当userInfo是代理时，需要判断UpdateBy的用户权限
			if userInfo.User.UserType == int32(users.UserType_UserTypeAgent) { // 代理
				// 如果UpdateBy是超管或公司，则显示admin
				if updateBy.UserType == int32(users.UserType_UserTypeAdmin) || updateBy.UserType == int32(users.UserType_UserTypeCompany) || lo.Contains(userInfo.User.Agents, updateByUserId) {
					updateByName = "admin"
				}
			}
		}

		item := &tgbot.GetBotListInfo{
			CompanyName:  companyName,
			AgentName:    agentName,
			Status:       bot.Status,
			BotName:      bot.BotName,
			BotTag:       int32(bot.BotType),
			DefLang:      bot.DefLang,
			UpdateTime:   updateTime,
			OperatorName: updateByName,
			Des:          bot.Description,
			CompanyId:    bot.CompanyID,
			AgentId:      bot.AgentID,
			BotId:        bot.ID,
		}
		list = append(list, item)
	}

	return &tgbot.GetBotListResponse{
		BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		List:         list,
		Total:        total,
	}, nil
}

func (l *GetBotListLogic) getAgentIDs(userId, agentId int64, userType users.UserType) ([]int64, error) {
	// 获取代理ID列表
	var (
		agentIDs []int64
		isSelf   bool = (agentId == -1)
	)

	//如果代理ID为-1，则获取代理的ID
	if isSelf {
		if userType == users.UserType_UserTypeAgent {
			agentIDs = []int64{userId}
		} else {
			agentIDs = []int64{0}
		}

		return agentIDs, nil
	}

	if agentId > 0 {
		return []int64{agentId}, nil
	}

	//如果代理ID大于0，则获取代理的子代理列表
	pagination := &users.Pagination{
		Page:     1,
		PageSize: 500,
	}
	for {
		agentList, err := l.svcCtx.RpcCli.GetUserRpcClient().GetDescendantAgentList(l.ctx, &users.GetDescendantAgentListRequest{
			UserId:      userId,
			IncludeSelf: true,
			Pagination:  pagination,
		})
		if err != nil || agentList == nil || len(agentList.Agents) == 0 {
			logx.WithContext(l.ctx).Errorf("GetBotList get descendant agent list err: %+v", err)
			return nil, err
		}

		ids := lo.Map(agentList.Agents, func(agent *users.Agent, _ int) int64 {
			return agent.User.Id
		})
		agentIDs = append(agentIDs, lo.Uniq(ids)...)
		if len(agentList.Agents) < int(pagination.PageSize) {
			break
		}
		pagination.Page++
	}
	// 添加公司ID
	agentIDs = append(agentIDs, agentId)
	return agentIDs, nil
}
