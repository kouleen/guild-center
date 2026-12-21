package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/kouleen/common/client"
	"github.com/kouleen/common/pkg/alloc"
	"github.com/kouleen/common/pkg/ctxutil"
	"github.com/kouleen/guild-center/modle"
	"github.com/kouleen/guild-center/repository"
	"github.com/kouleen/idl/kitex_gen/guild"
	"github.com/kouleen/idl/kitex_gen/rpc"
	"github.com/kouleen/idl/kitex_gen/workflow"
)

func QueryHeaderPage(ctx context.Context, req *guild.GuildHeaderRequest) (resp *guild.GuildHeaderPageResponse, err error) {
	list, total, err := repository.QueryHeaderPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*guild.GuildHeaderResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &guild.GuildHeaderPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryHeaderList(ctx context.Context, req *guild.GuildHeaderRequest) (resp []*guild.GuildHeaderResponse, err error) {
	list, err := repository.QueryHeaderList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*guild.GuildHeaderResponse, len(list))
	for index, dictHeader := range list {
		respList[index] = dictHeader.ConvertResp()
	}
	return respList, nil
}

func QueryHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp *guild.GuildHeaderResponse, err error) {
	item, err := repository.QueryHeaderById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	segmentAlloc, err := alloc.NewSegmentAlloc(ctx, "guild_header")
	if err != nil {
		return
	}
	obfuscate, err := segmentAlloc.NextObfuscate(ctx)
	if err != nil {
		return
	}
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.GuildHeader{
		ID:          id,
		GuildNumber: obfuscate,
		GuildName:   req.GetGuildName(),
		GuildLogo:   req.GetGuildLogo(),
		GuildType:   req.GuildType,
		Slogan:      req.GetSlogan(),
		GuildIntro:  req.GetGuildIntro(),
		Status:      req.Status,
		FlowNo:      req.GetFlowNo(),
		Remark:      req.GetRemark(),
		CreatedBy:   ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateHeader(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func CommitHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryHeaderById(ctx, req.GetId())
	if err != nil {
		return
	}
	process, err := client.GetWorkflowRpc(ctx).SaveWorkflowProcess(ctx, &workflow.WorkflowProcessRequest{
		Module:   rpc.GUILD_RPC_SERVER,
		Business: item.TableName(),
		TradeNo:  strconv.FormatInt(item.ID, 10),
		Remark:   req.GetRemark(),
	})
	if err != nil {
		return
	}
	item.FlowNo = process.FlowNo
	item.GuildName = req.GetGuildName()
	item.GuildLogo = req.GetGuildLogo()
	item.GuildType = req.GuildType
	item.Slogan = req.GetSlogan()
	item.GuildIntro = req.GetGuildIntro()
	status := req.GetStatus() + 1
	item.Status = &status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateHeader(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryHeaderById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.GuildName = req.GetGuildName()
	item.GuildLogo = req.GetGuildLogo()
	item.GuildType = req.GuildType
	item.Slogan = req.GetSlogan()
	item.GuildIntro = req.GetGuildIntro()
	item.Status = req.Status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateHeader(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteHeader(ctx context.Context, req *guild.GuildHeaderRequest) (resp bool, err error) {
	itemList, err := repository.QueryHeaderByIdList(ctx, req.GetIdList())
	if err != nil {
		return
	}
	closeStatus := modle.CLOSED
	for _, item := range itemList {
		// 不是待提交和驳回状态
		if modle.PREPARE != *item.Status && modle.REJECTED != *item.Status {
			return false, errors.New("deleting an enable room is prohibited")
		}
		item.Status = &closeStatus
		item.UpdatedBy = ctxutil.GetUserId(ctx)
	}

	if err = repository.BatchUpdateHeader(ctx, itemList); err != nil {
		return false, err
	}
	return true, nil
}

func ReviewHeader(ctx context.Context, req *guild.GuildHeaderRequest) (err error) {
	now := time.Now()
	item, err := repository.QueryHeaderByFlowNo(ctx, req.GetFlowNo())
	if err != nil {
		return
	}
	if item == nil {
		return errors.New("no such flow no")
	}
	// 状态不是审批中
	if *item.Status != modle.REVIEW {
		return errors.New("incorrect status")
	}
	item.Status = req.Status
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateHeader(ctx, item); err != nil {
		return err
	}
	return nil
}
