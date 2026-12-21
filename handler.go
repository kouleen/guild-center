package main

import (
	"context"

	"github.com/kouleen/guild-center/handle"
	guild "github.com/kouleen/idl/kitex_gen/guild"
)

// GuildServiceImpl implements the last service interface defined in the IDL.
type GuildServiceImpl struct{}

// QueryGuildHeaderPage implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildHeaderPage(ctx context.Context, req *guild.GuildHeaderRequest) (resp *guild.GuildHeaderPageResponse, err error) {
	return handle.QueryHeaderPage(ctx, req)
}

// QueryGuildHeaderList implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildHeaderList(ctx context.Context, req *guild.GuildHeaderRequest) (resp []*guild.GuildHeaderResponse, err error) {
	return handle.QueryHeaderList(ctx, req)
}

// QueryGuildHeader implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp *guild.GuildHeaderResponse, err error) {
	return handle.QueryHeader(ctx, req)
}

// CreateGuildHeader implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) CreateGuildHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return handle.CreateHeader(ctx, req)
}

// CommitGuildHeader implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) CommitGuildHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return handle.CommitHeader(ctx, req)
}

// UpdateGuildHeader implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) UpdateGuildHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return handle.UpdateHeader(ctx, req)
}

// DeleteGuildHeader implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) DeleteGuildHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	return handle.DeleteHeader(ctx, req)
}

// QueryGuildMemberPage implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildMemberPage(ctx context.Context, req *guild.GuildMemberRequest) (resp *guild.GuildMemberPageResponse, err error) {
	return handle.QueryMemberPage(ctx, req)
}

// QueryGuildMemberList implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildMemberList(ctx context.Context, req *guild.GuildMemberRequest) (resp []*guild.GuildMemberResponse, err error) {
	return handle.QueryMemberList(ctx, req)
}

// QueryGuildMember implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildMember(ctx context.Context, req *guild.GuildMemberRequest) (resp *guild.GuildMemberResponse, err error) {
	return handle.QueryMember(ctx, req)
}

// CreateGuildMember implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) CreateGuildMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	return handle.CreateMember(ctx, req)
}

// UpdateGuildMember implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) UpdateGuildMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	return handle.UpdateMember(ctx, req)
}

// DeleteGuildMember implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) DeleteGuildMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	return handle.DeleteMember(ctx, req)
}

// QueryGuildChangePage implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildChangePage(ctx context.Context, req *guild.GuildChangeRequest) (resp *guild.GuildChangePageResponse, err error) {
	return handle.QueryChangePage(ctx, req)
}

// QueryGuildChangeList implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildChangeList(ctx context.Context, req *guild.GuildChangeRequest) (resp []*guild.GuildChangeResponse, err error) {
	return handle.QueryChangeList(ctx, req)
}

// QueryGuildChange implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) QueryGuildChange(ctx context.Context, req *guild.GuildChangeRequest) (resp *guild.GuildChangeResponse, err error) {
	return handle.QueryChange(ctx, req)
}

// CreateGuildChange implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) CreateGuildChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	return handle.CreateChange(ctx, req)
}

// UpdateGuildChange implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) UpdateGuildChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	return handle.UpdateChange(ctx, req)
}

// DeleteGuildChange implements the GuildServiceImpl interface.
func (s *GuildServiceImpl) DeleteGuildChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	return handle.DeleteChange(ctx, req)
}
