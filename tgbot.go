package main

import (
	"context"
	"flag"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/server"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/tgbot.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)

	go func() {
		if err := ctx.BotManager.LoadBot(context.Background()); err != nil {
			logx.Errorf("main LoadBot failed: %v", err)
			// todo 终止服务/重新启动
		}
	}()

	go func() {
		if err := ctx.TgCallBackServer.StartWebhookServer(); err != nil {
			logx.Errorf("main webhook server failed: %v", err)
			// todo 终止服务/重新启动
		}
	}()

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		tgbot.RegisterTgBotServer(grpcServer, server.NewTgBotServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	logx.Errorf("main starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
