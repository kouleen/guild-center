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

func QueryChangePage(ctx context.Context, req *guild.GuildChangeRequest) (resp *guild.GuildChangePageResponse, err error) {
	list, total, err := repository.QueryChangePage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*guild.GuildChangeResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &guild.GuildChangePageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryChangeList(ctx context.Context, req *guild.GuildChangeRequest) (resp []*guild.GuildChangeResponse, err error) {
	list, err := repository.QueryChangeList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*guild.GuildChangeResponse, len(list))
	for index, dictHeader := range list {
		respList[index] = dictHeader.ConvertResp()
	}
	return respList, nil
}

func QueryChange(ctx context.Context, req *guild.GuildChangeRequest) (resp *guild.GuildChangeResponse, err error) {
	item, err := repository.QueryChangeById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	line := &modle.GuildChange{
		ID:         id,
		MemberId:   req.GetMemberId(),
		ChangeType: req.GetChangeType(),
		BeforeRole: req.BeforeRole,
		AfterRole:  req.AfterRole,
		Remark:     req.GetRemark(),
		CreatedBy:  ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateChange(ctx, line); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryChangeById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.MemberId = req.GetMemberId()
	item.ChangeType = req.GetChangeType()
	item.BeforeRole = req.BeforeRole
	item.AfterRole = req.AfterRole
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateChange(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteChange(ctx context.Context, req *guild.GuildChangeRequest) (resp bool, err error) {
	if err = repository.BatchDeleteChange(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}
