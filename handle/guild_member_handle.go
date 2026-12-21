package handle

import (
	"context"

	"github.com/kouleen/guild-center/service"
	"github.com/kouleen/idl/kitex_gen/guild"
)

func QueryMemberPage(ctx context.Context, req *guild.GuildMemberRequest) (resp *guild.GuildMemberPageResponse, err error) {
	return service.QueryMemberPage(ctx, req)
}

func QueryMemberList(ctx context.Context, req *guild.GuildMemberRequest) (resp []*guild.GuildMemberResponse, err error) {
	return service.QueryMemberList(ctx, req)
}

func QueryMember(ctx context.Context, req *guild.GuildMemberRequest) (resp *guild.GuildMemberResponse, err error) {
	return service.QueryMember(ctx, req)
}

func CreateMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	return service.CreateMember(ctx, req)
}

func UpdateMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	return service.UpdateMember(ctx, req)
}

func DeleteMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	return service.DeleteMember(ctx, req)
}
