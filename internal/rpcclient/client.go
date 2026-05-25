package rpcclient

import (
	"sync"

	"git.168tzi.com/cash/common/protocol/cashFlow"
	"git.168tzi.com/cash/common/protocol/finance"
	"git.168tzi.com/cash/common/protocol/reports"
	"git.168tzi.com/cash/common/protocol/sms"
	"git.168tzi.com/cash/common/protocol/system"
	"git.168tzi.com/cash/common/protocol/userGroup"
	"git.168tzi.com/cash/common/protocol/users"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
)

type RpcClient struct {
	UserCli zrpc.Client
	UserCfg zrpc.RpcClientConf
	UserMtx *sync.Mutex

	SystemCli zrpc.Client
	SystemCfg zrpc.RpcClientConf
	SystemMtx *sync.Mutex

	FinanceCli zrpc.Client
	FinanceCfg zrpc.RpcClientConf
	FinanceMtx *sync.Mutex

	CashflowCli zrpc.Client
	CashflowCfg zrpc.RpcClientConf
	CashflowMtx *sync.Mutex

	UserGroupMemberVipCli zrpc.Client
	UserGroupMemberVipCfg zrpc.RpcClientConf
	UserGroupMemberVipMtx *sync.Mutex

	ReportsCli zrpc.Client
	ReportsCfg zrpc.RpcClientConf
	ReportsMtx *sync.Mutex

	SmsCli zrpc.Client
	SmsCfg zrpc.RpcClientConf
	SmsMtx *sync.Mutex
}

func (r *RpcClient) GetUserRpcClient() users.UsersClient {
	r.UserMtx.Lock()
	defer r.UserMtx.Unlock()
	if r.UserCli == nil {
		cli, err := zrpc.NewClient(r.UserCfg)
		if err != nil {
			logx.Errorf("init user rpc client err(%+v)", err)
		} else {
			r.UserCli = cli
		}
	}
	return users.NewUsersClient(r.UserCli.Conn())
}

func (r *RpcClient) GetSystemRpcClient() system.SystemClient {
	r.SystemMtx.Lock()
	defer r.SystemMtx.Unlock()
	if r.SystemCli == nil {
		cli, err := zrpc.NewClient(r.SystemCfg)
		if err != nil {
			logx.Errorf("init system rpc client err(%+v)", err)
		} else {
			r.SystemCli = cli
		}
	}
	return system.NewSystemClient(r.SystemCli.Conn())
}
func (r *RpcClient) GetCashflowClient() cashFlow.CashFlowClient {
	r.CashflowMtx.Lock()
	defer r.CashflowMtx.Unlock()
	if r.CashflowCli == nil {
		cli, err := zrpc.NewClient(r.CashflowCfg)
		if err != nil {
			logx.Errorf("init cashflow rpc client err(%+v)", err)
			return nil
		}
		r.CashflowCli = cli
	}
	if r.CashflowCli == nil {
		return nil
	}
	return cashFlow.NewCashFlowClient(r.CashflowCli.Conn())
}

func (r *RpcClient) GetFinanceRpcClient() finance.FinanceClient {
	r.FinanceMtx.Lock()
	defer r.FinanceMtx.Unlock()
	if r.FinanceCli == nil {
		cli, err := zrpc.NewClient(r.FinanceCfg)
		if err != nil {
			logx.Errorf("init finance rpc client err(%+v)", err)
		} else {
			r.FinanceCli = cli
		}
	}
	return finance.NewFinanceClient(r.FinanceCli.Conn())
}

func (r *RpcClient) GetUserGroupMemberVipRpcClient() userGroup.MemberVipClient {
	r.UserGroupMemberVipMtx.Lock()
	defer r.UserGroupMemberVipMtx.Unlock()
	if r.UserGroupMemberVipCli == nil {
		cli, err := zrpc.NewClient(r.UserGroupMemberVipCfg)
		if err != nil {
			logx.Errorf("init user group rpc client err(%+v)", err)
		} else {
			r.UserGroupMemberVipCli = cli
		}
	}
	return userGroup.NewMemberVipClient(r.UserGroupMemberVipCli.Conn())
}

func (r *RpcClient) GetReportsRpcClient() reports.ReportsClient {
	r.ReportsMtx.Lock()
	defer r.ReportsMtx.Unlock()
	if r.ReportsCli == nil {
		cli, err := zrpc.NewClient(r.ReportsCfg)
		if err != nil {
			logx.Errorf("init reports rpc client err(%+v)", err)
		} else {
			r.ReportsCli = cli
		}
	}
	return reports.NewReportsClient(r.ReportsCli.Conn())
}

func (r *RpcClient) GetSmsRpcClient() sms.SmsClient {
	r.SmsMtx.Lock()
	defer r.SmsMtx.Unlock()
	if r.SmsCli == nil {
		cli, err := zrpc.NewClient(r.SmsCfg)
		if err != nil {
			logx.Errorf("init sms rpc client err(%+v)", err)
			return nil
		}
		r.SmsCli = cli
	}
	if r.SmsCli == nil {
		return nil
	}
	return sms.NewSmsClient(r.SmsCli.Conn())
}
