package logic

import (
	"context"
	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/users"
	"git.168tzi.com/cash/common/svcErr"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckAddBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckAddBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckAddBotLogic {
	return &CheckAddBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取bot list
func (l *CheckAddBotLogic) CheckAddBot(in *tgbot.CheckAddBotRequest) (*tgbot.CheckAddBotResponse, error) {
	pagination := &system.Pagination{
		Page:     1,
		PageSize: 20,
	}
	if in.AgentId < 0 {
		in.AgentId = 0
	}

	// 需要区分会员
	memberType := int32(system.MemberType_MtDIRECT)
	if in.AgentId > 0 {
		memberType = int32(system.MemberType_MtAGENT)
	}
	// 获取公司域名
	sysApiResp, err := system.NewSystemClient(l.svcCtx.RpcCli.SysCli.Conn()).ListSysLinkSettings(l.ctx, &system.ListSysLinkSettingsRequest{
		CompanyId:  in.CompanyId,
		LoginType:  int32(users.UserType_UserTypeMember),
		Pagination: pagination,
		MemberType: memberType,
	})
	if err != nil {
		logx.WithContext(l.ctx).Errorf("CheckAddBot ListSysLinkSettings error: %v, CompanyId(%d)", err, in.CompanyId)
		return &tgbot.CheckAddBotResponse{
			BaseResponse: packageBaseResponse(svcErr.SvcErrorRpcService, svcErr.ErrorRpcServiceTxt),
		}, nil
	}

	logx.WithContext(l.ctx).Errorf("CheckAddBot companyID(%d) sysApiResp(%+v)", in.CompanyId, sysApiResp)
	companyUrls := make([]string, 0)
	hasPermission := true
	for _, setting := range sysApiResp.SysLinkSettings {
		// 会员 && h5启用
		if setting.LoginType == int32(users.UserType_UserTypeMember) && setting.IsWebChange == int32(system.SwitchStatus_ON) {
			companyUrls = append(companyUrls, setting.Url)
		}
	}
	if len(companyUrls) == 0 {
		logx.WithContext(l.ctx).Errorf("CheckAddBot companyID(%d) no companyUrls", in.CompanyId)
		hasPermission = false
	}
	logx.WithContext(l.ctx).Infof("CheckAddBot companyUrls: %+v", companyUrls)

	return &tgbot.CheckAddBotResponse{
		BaseResponse:  packageBaseResponse(svcErr.Success, svcErr.SuccessTxt),
		HasPermission: hasPermission,
	}, nil
}
