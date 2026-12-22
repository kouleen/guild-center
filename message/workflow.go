package message

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/google/uuid"
	"github.com/kouleen/common/message"
	"github.com/kouleen/common/pkg/ctxutil"
	"github.com/kouleen/common/pkg/logutil"
	"github.com/kouleen/guild-center/service"
	"github.com/kouleen/idl/kitex_gen/common"
	"github.com/kouleen/idl/kitex_gen/guild"
	"github.com/kouleen/idl/kitex_gen/workflow"
)

type WorkflowReview struct{}

func (WorkflowReview) Queue() string {
	return common.GUILD_FLOW_REVIEW_QUEUE
}

func (WorkflowReview) HandleMessage(ctx context.Context, msg *message.Message) error {
	ctx = ctxutil.SetMeta(ctx, msg.TraceID, -1)
	defer func() {
		if err := recover(); err != nil {
			logutil.CtxError(ctx, "recover panic err: %#v", err)
		}
	}()
	var req workflow.WorkflowProcessRequest
	if err := json.Unmarshal(msg.Body, &req); err != nil {
		return err
	}
	if err := checkWorkflowReviewReq(&req); err != nil {
		return err
	}
	ctx = ctxutil.SetMeta(ctx, msg.TraceID, req.GetCreatedBy())
	status := req.GetStatus() - 1
	if err := service.ReviewHeader(ctx, &guild.GuildHeaderRequest{
		FlowNo: req.FlowNo,
		Status: &status,
	}); err != nil {
		logutil.CtxError(ctx, "review header err: %#v", err)
		req.Remark = err.Error()
		messageByte, errMarshal := json.Marshal(&req)
		if errMarshal != nil {
			logger.CtxErrorf(ctx, "errMarshal: %v", errMarshal)
			return nil
		}
		if msgErr := message.SendToQueue(context.Background(), "workflow.flow.fail.queue", &message.Message{
			TraceID:     ctxutil.GetTraceId(ctx),
			MessageID:   strconv.Itoa(int(uuid.New().ID())),
			ContentType: "application/json",
			Body:        messageByte,
			Headers:     make(map[string]any),
		}); msgErr != nil {
			logger.CtxErrorf(ctx, "send workflow review fail error: %v", err)
		}
	}
	return nil
}

func init() {
	message.MustRegisterConsumer(new(WorkflowReview))
}

func checkWorkflowReviewReq(req *workflow.WorkflowProcessRequest) error {
	if req.GetTradeNo() == "" {
		return errors.New("empty trade number is not allowed")
	}
	if req.GetBusiness() == "" {
		return errors.New("empty business is not allowed")
	}
	return nil
}
