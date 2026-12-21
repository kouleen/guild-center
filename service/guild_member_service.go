package service

import (
	"context"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/kouleen/common/pkg/ctxutil"
	"github.com/kouleen/guild-center/modle"
	"github.com/kouleen/guild-center/repository"
	"github.com/kouleen/idl/kitex_gen/guild"
)

func QueryMemberPage(ctx context.Context, req *guild.GuildMemberRequest) (resp *guild.GuildMemberPageResponse, err error) {
	list, total, err := repository.QueryMemberPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*guild.GuildMemberResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &guild.GuildMemberPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryMemberList(ctx context.Context, req *guild.GuildMemberRequest) (resp []*guild.GuildMemberResponse, err error) {
	list, err := repository.QueryMemberList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*guild.GuildMemberResponse, len(list))
	for index, dictHeader := range list {
		respList[index] = dictHeader.ConvertResp()
	}
	return respList, nil
}

func QueryMember(ctx context.Context, req *guild.GuildMemberRequest) (resp *guild.GuildMemberResponse, err error) {
	item, err := repository.QueryMemberById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	line := &modle.GuildMember{
		ID:        id,
		GuildId:   req.GetGuildId(),
		UserId:    req.GetUserId(),
		Role:      req.Role,
		Status:    req.Status,
		Remark:    req.GetRemark(),
		CreatedBy: ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateMember(ctx, line); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryMemberById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.GuildId = req.GetGuildId()
	item.UserId = req.GetUserId()
	item.Role = req.Role
	item.Status = req.Status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateMember(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteMember(ctx context.Context, req *guild.GuildMemberRequest) (resp bool, err error) {
	if err = repository.BatchDeleteMember(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}
