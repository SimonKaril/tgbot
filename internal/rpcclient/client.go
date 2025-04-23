package rpcclient

import "github.com/zeromicro/go-zero/zrpc"

type RpcClient struct {
	UsersCli     zrpc.Client
	SysCli       zrpc.Client
	FinanceCli   zrpc.Client
	UserGroupCli zrpc.Client
}
