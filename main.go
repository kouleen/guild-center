package main

import (
	"github.com/cloudwego/kitex/server"
	"github.com/kouleen/common/bootstrap"
	"github.com/kouleen/common/middleware"
	_ "github.com/kouleen/guild-center/message"
	"github.com/kouleen/idl/kitex_gen/guild/guildservice"
	"github.com/kouleen/idl/kitex_gen/rpc"
)

func main() {
	bootstrap.Run(rpc.GUILD_RPC_SERVER, func(option ...server.Option) server.Server {
		return guildservice.NewServer(new(GuildServiceImpl), option...)
	}, bootstrap.WithServerMiddleware(middleware.RpcServerMiddleware))
}
