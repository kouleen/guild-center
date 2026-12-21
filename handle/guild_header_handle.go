package handle

import (
	"context"

	"github.com/kouleen/guild-center/service"
	"github.com/kouleen/idl/kitex_gen/guild"
)

func QueryHeaderPage(ctx context.Context, req *guild.GuildHeaderRequest) (resp *guild.GuildHeaderPageResponse, err error) {
	return service.QueryHeaderPage(ctx, req)
}

func QueryHeaderList(ctx context.Context, req *guild.GuildHeaderRequest) (resp []*guild.GuildHeaderResponse, err error) {
	return service.QueryHeaderList(ctx, req)
}

func QueryHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp *guild.GuildHeaderResponse, err error) {
	return service.QueryHeader(ctx, req)
}

func CreateHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return service.CreateHeader(ctx, req)
}

func CommitHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return service.CommitHeader(ctx, req)
}

func UpdateHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return service.UpdateHeader(ctx, req)
}

func DeleteHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return service.DeleteHeader(ctx, req)
}
