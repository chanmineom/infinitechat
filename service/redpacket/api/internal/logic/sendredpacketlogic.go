// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	commonconst "github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/common/txctx"
	commontypes "github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/algorithm"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/money"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/redpacket"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/types"
	"github.com/chanmineom/infinitechat/service/redpacket/model/red_packet"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendRedPacketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendRedPacketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendRedPacketLogic {
	return &SendRedPacketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendRedPacketLogic) SendRedPacket(req *types.RedPacketSendReq) (resp *types.RedPacketSendResp, err error) {
	totalFen, err := money.YuanToFen(req.Body.TotalAmount)
	if err != nil {
		return nil, errorx.WithMsg(errorx.ErrParams, "红包金额格式错误")
	}
	if totalFen <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "红包金额必须大于0")
	}
	if totalFen < int64(req.Body.TotalCount) {
		return nil, errorx.WithMsg(errorx.ErrParams, "红包总金额不能少于红包数量（每个红包至少1分）")
	}
	if float64(totalFen)/float64(req.Body.TotalCount)/constants.YuanToFenMultiplier > constants.MaxSingleAmountYuan {
		return nil, errorx.WithMsg(errorx.ErrParams, fmt.Sprintf("单个红包金额不能超过%d元", constants.MaxSingleAmountYuan))
	}

	redPacketID := idgen.Next()
	now := time.Now()

	err = txctx.WithTransaction(l.ctx, l.svcCtx.DB, func(ctx context.Context) error {
		if err := redpacket.DeductBalance(ctx, l.svcCtx, req.SenderId, totalFen); err != nil {
			return errorx.WithMsg(errorx.ErrOperation, "余额不足或扣款失败")
		}
		if _, err := l.svcCtx.RedPacketModel.InsertTx(ctx, &red_packet.RedPacket{
			RedPacketId: redPacketID,
			SenderId:    req.SenderId,
			SessionId:   req.SessionId,
			SessionType: sql.NullInt64{
				Int64: int64(req.SessionType),
				Valid: true,
			},
			RedPacketWrapperText: req.Body.RedPacketWrapperText,
			RedPacketType:        int64(req.Body.RedPacketType),
			TotalAmount:          totalFen,
			TotalCount:           int64(req.Body.TotalCount),
			Status:               constants.StatusNotCompleted,
			CreatedTime:          now,
			UpdatedTime:          now,
		}); err != nil {
			return errorx.WithCause(errorx.ErrSystem, err)
		}
		redpacket.InsertBalanceLog(ctx, l.svcCtx, req.SenderId, -totalFen, constants.BalanceLogTypeSend, redPacketID)
		return nil
	})
	if err != nil {
		return nil, err
	}

	var amounts []int64
	if req.Body.RedPacketType == constants.TypeNormal {
		amounts, err = algorithm.AllocateNormal(totalFen, int(req.Body.TotalCount))
	} else {
		amounts, err = algorithm.AllocateRandom(totalFen, int(req.Body.TotalCount))
	}
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	redpacket.InitPool(l.svcCtx, redPacketID, amounts)

	messageID := l.sendMessage(req, redPacketID)

	if l.svcCtx.Kafka != nil {
		_ = l.svcCtx.Kafka.Push(l.ctx, constants.TopicRedpacketCreation, map[string]any{
			"redPacketId": redPacketID,
			"createTime":  time.Now().UnixMilli(),
		})
	}
	return &types.RedPacketSendResp{
		RedPacketId: redPacketID,
		MessageId:   messageID,
	}, nil
}

func (l *SendRedPacketLogic) sendMessage(req *types.RedPacketSendReq, redPacketID int64) int64 {
	if l.svcCtx.Kafka == nil {
		return 0
	}

	now := time.Now()
	messageID := idgen.Next()
	msg := &commontypes.MessageRequest{
		SessionId:       req.SessionId,
		SenderId:        req.SenderId,
		Type:            commontypes.MessageTypeRedPacket,
		SessionType:     int(req.SessionType),
		ClientMessageId: req.ClientMessageId,
		MessageId:       messageID,
		CreatedTime:     &now,
		Body: &commontypes.MessageBody{
			RedPacketId:          strconv.FormatInt(redPacketID, 10),
			RedPacketWrapperText: req.Body.RedPacketWrapperText,
		},
	}

	if req.SessionType == constants.SessionTypeSingle {
		msg.ReceiverId = req.ReceiverId
		if msg.ReceiverId == nil {
			l.Errorf("single chat red packet without receiver, sessionId=%d", req.SessionId)
			return 0
		}
	} else if req.ReceiverId != nil {
		l.Errorf("group red packet with receiver, sessionId=%d", req.SessionId)
		return 0
	}

	_ = l.svcCtx.Kafka.Push(l.ctx, commonconst.KafkaTopicMessageStore, msg)
	_ = l.svcCtx.Kafka.KPush(l.ctx, commonconst.KafkaTopicMessagePush, strconv.FormatInt(req.SessionId, 10), msg)
	return messageID
}
