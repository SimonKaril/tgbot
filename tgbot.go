package main

import (
	"context"
	"flag"

	"git.168tzi.com/cash/common/logx/logwriter"
	"git.168tzi.com/cash/common/rpc/interceptor/rpcserver"
	"git.168tzi.com/cash/tgbot/internal/config"
	"git.168tzi.com/cash/tgbot/internal/server"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"git.168tzi.com/cash/tgbot/types/tgbot"
	"git.168tzi.com/cash/tgbot/workflows"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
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

	mainContext := context.Background()
	logx.WithContext(mainContext).Errorf("config : %+v", c)

	ctx := svc.NewServiceContext(c)
	c.MustSetUp()

	logx.SetWriter(logwriter.NewDefaultWriter(c.Log, c.Name))

	workers := workflows.Init(ctx)
	for _, w := range workers {
		err := w.Start()
		if err != nil {
			logx.Errorf("unable to start Worker (%+v)", err)
			panic(0)
		}
	}
	defer func() {
		for _, w := range workers {
			w.Stop()
		}
	}()

	go func() {
		if err := ctx.BotManager.LoadBot(mainContext); err != nil {
			panic(err)
		}
	}()
	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		tgbot.RegisterTgBotServer(grpcServer, server.NewTgBotServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	s.AddUnaryInterceptors(rpcserver.MetadataInterceptor)
	defer s.Stop()

	logx.WithContext(mainContext).Errorf("main starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
