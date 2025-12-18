package logic

import (
	"context"
	"time"

	"git.168tzi.com/cash/common/protocol/users"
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
	logx.WithContext(l.ctx).Infof("GetBotList param: %+v", in)

	userInfo, err := users.NewUsersClient(l.svcCtx.RpcCli.UsersCli.Conn()).GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.UserId})
	if err != nil || userInfo == nil {
		logx.WithContext(l.ctx).Errorf("GetBotList userRegisterAndLogin get user info err: %+v", err)
		return nil, err
	}

	companyInfo, err := users.NewUsersClient(l.svcCtx.RpcCli.UsersCli.Conn()).GetUserInfoByUserId(l.ctx, &users.GetUserInfoByUserIdRequest{UserId: in.CompanyId})
	if err != nil || companyInfo == nil {
		logx.WithContext(l.ctx).Errorf("GetBotList userRegisterAndLogin get company info err: %+v", err)
		return nil, err
	}
	if in.SearchTimeType == 0 {
		in.SearchTimeType = 2
	}

	// 解析时间参数
	var startTime, endTime int64
	if in.StartTime != "" && in.EndTime != "" {
		// 加载公司时区
		loc, err := time.LoadLocation(companyInfo.CompanyExtra.Timezone)
		if err != nil {
			l.Logger.Errorf("GetBotList load timezone err, timezone(%s), err(%+v)", companyInfo.CompanyExtra.Timezone, err)
			// 时区加载失败时使用 UTC
			loc = time.UTC
		}

		// 在公司时区下解析时间字符串
		startTimeParsed, err := time.ParseInLocation("2006-01-02 15:04:05", in.StartTime, loc)
		if err != nil {
			l.Logger.Errorf("GetBotList parse startTime err, in(%+v), err(%+v)", in, err)
			return &tgbot.GetBotListResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
			}, nil
		}
		endTimeParsed, err := time.ParseInLocation("2006-01-02 15:04:05", in.EndTime, loc)
		if err != nil {
			l.Logger.Errorf("GetBotList parse endTime err, in(%+v), err(%+v)", in, err)
			return &tgbot.GetBotListResponse{
				BaseResponse: packageBaseResponse(svcErr.SvcErrorParam, svcErr.ErrorParamTxt),
			}, nil
		}

		// 转换为 UTC+0 时区的时间戳（毫秒）
		startTime = startTimeParsed.UTC().UnixMilli()
		endTime = endTimeParsed.UTC().UnixMilli()

		logx.WithContext(l.ctx).Infof("GetBotList time conversion: timezone(%s), startTime(%s->%d), endTime(%s->%d)",
			companyInfo.CompanyExtra.Timezone, in.StartTime, startTime, in.EndTime, endTime)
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
		in.UserId,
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

	// 将map转换为切片
	userIDs := make([]int64, 0, len(userIDSet))
	for userID := range userIDSet {
		userIDs = append(userIDs, userID)
	}

	// 调用users服务获取用户信息
	userInfoMap := make(map[int64]*users.User)
	if len(userIDs) > 0 {
		userResp, err := users.NewUsersClient(l.svcCtx.RpcCli.UsersCli.Conn()).ListUser(l.ctx, &users.ListUserRequest{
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
		// 如果userInfo是代理，只能看到包含在User.Agents里的数据
		if userInfo.User.UserType == int32(users.UserType_UserTypeAgent) {
			if bot.AgentID == 0 {
				// 公司的agent代理不允许查看
				continue
			}
			// 检查代理是否是该bot的主人上级
			isAllowed := false
			if bot.AgentID == userInfo.User.Id {
				isAllowed = true
			}
			curUser, ok := userInfoMap[bot.AgentID]
			if ok && !isAllowed {
				for _, agentId := range curUser.Agents {
					if agentId == userInfo.User.Id {
						isAllowed = true
						break
					}
				}
			}
			// 如果不在允许的列表中，跳过这个bot
			if !isAllowed {
				continue
			}
		}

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
			// 当userInfo是代理时，需要判断UpdateBy的用户权限
			if userInfo.User.UserType == int32(users.UserType_UserTypeAgent) { // 代理
				// 如果UpdateBy是超管或公司，则显示admin
				if updateBy.UserType == int32(users.UserType_UserTypeAdmin) || updateBy.UserType == int32(users.UserType_UserTypeCompany) {
					updateByName = "admin"
				} else {
					// 检查UpdateBy的Agents是否包含userInfo的UserId
					containsUser := false
					if bot.AgentID == userInfo.User.Id {
						containsUser = true
					} else {
						for _, agentId := range updateBy.Agents {
							if agentId == userInfo.User.Id {
								containsUser = true
								break
							}
						}
					}
					if !containsUser {
						updateByName = "admin"
					}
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
		}
		list = append(list, item)
	}

	return &tgbot.GetBotListResponse{
		BaseResponse: packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		List:         list,
		Total:        total,
	}, nil
}
