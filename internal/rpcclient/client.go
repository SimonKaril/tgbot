package rpcclient

import "github.com/zeromicro/go-zero/zrpc"

type RpcClient struct {
	UsersCli   zrpc.Client
	SysCli     zrpc.Client
	AcCli      zrpc.Client
	FinanceCli zrpc.Client
}
