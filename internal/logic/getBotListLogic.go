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

	// 组装响应数据
	list := make([]*tgbot.GetBotListInfo, 0, len(botList))
	for _, bot := range botList {
		updateTime := time.UnixMilli(bot.UpdatedAt).Format("2006-01-02 15:04:05")

		// 获取公司名称和代理名称
		var companyName, agentName, updateByName string
		if companyUser, ok := userInfoMap[bot.CompanyID]; ok {
			companyName = companyUser.Account
			if companyUser.NickName != "" {
				companyName = companyUser.NickName
			}
		}
		if agentUser, ok := userInfoMap[bot.AgentID]; ok {
			agentName = agentUser.Account
			if agentUser.NickName != "" {
				agentName = agentUser.NickName
			}
		}
		if updateBy, ok := userInfoMap[bot.UpdateBy]; ok {
			updateByName = updateBy.Account
			if updateBy.NickName != "" {
				updateByName = updateBy.NickName
			}
			// 当userInfo是代理时，需要判断UpdateBy的用户权限
			if userInfo.User.UserType == int32(users.UserType_UserTypeAgent) { // 代理
				// 如果UpdateBy是超管或公司，则显示admin
				if updateBy.UserType == int32(users.UserType_UserTypeAdmin) || updateBy.UserType == int32(users.UserType_UserTypeCompany) {
					updateByName = "admin"
				} else {
					// 检查UpdateBy的Agents是否包含userInfo的UserId
					containsUser := false
					for _, agentId := range updateBy.Agents {
						if agentId == userInfo.User.Id {
							containsUser = true
							break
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
