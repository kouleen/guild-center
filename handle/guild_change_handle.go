package handle

import (
	"context"

	"github.com/kouleen/guild-center/service"
	"github.com/kouleen/idl/kitex_gen/guild"
)

func QueryChangePage(ctx context.Context, req *guild.GuildChangeRequest) (resp *guild.GuildChangePageResponse, err error) {
	return service.QueryChangePage(ctx, req)
}

func QueryChangeList(ctx context.Context, req *guild.GuildChangeRequest) (resp []*guild.GuildChangeResponse, err error) {
	return service.QueryChangeList(ctx, req)
}

func QueryChange(ctx context.Context, req *guild.GuildChangeRequest) (resp *guild.GuildChangeResponse, err error) {
	return service.QueryChange(ctx, req)
}

func CreateChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	return service.CreateChange(ctx, req)
}

func UpdateChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	return service.UpdateChange(ctx, req)
}

func DeleteChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	return service.DeleteChange(ctx, req)
}
