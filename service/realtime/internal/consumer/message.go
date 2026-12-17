package consumer

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/chanmineom/infinitechat/common/types"
	rtc "github.com/chanmineom/infinitechat/service/realtime/internal/constants"
	"github.com/chanmineom/infinitechat/service/realtime/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/userrpc"
	"github.com/zeromicro/go-zero/core/logx"
)

// Message 将聊天消息推送给在线用户。
type Message struct {
	svcCtx *svc.ServiceContext
}

// NewMessage 返回一个消息消费者。
func NewMessage(svcCtx *svc.ServiceContext) *Message {
	return &Message{
		svcCtx: svcCtx,
	}
}

// Consume 处理一条 Kafka 消息。
func (c *Message) Consume(ctx context.Context, key, value string) error {
	var req types.MessageRequest
	if err := json.Unmarshal([]byte(value), &req); err != nil {
		logx.WithContext(ctx).Errorf("realtime: parse message: %v", err)
		return nil
	}

	switch req.SessionType {
	case rtc.SessionTypeSingle:
		c.single(ctx, &req)
	case rtc.SessionTypeGroup:
		c.group(ctx, &req)
	case rtc.SessionTypeRobot:
		logx.WithContext(ctx).Infof("realtime: robot message ignored, sessionId=%d", req.SessionId)
	default:
		logx.WithContext(ctx).Infof("realtime: unknown sessionType=%d", req.SessionType)
	}
	return nil
}

func (c *Message) single(ctx context.Context, req *types.MessageRequest) {
	resp := responseof(req)
	payload, err := json.Marshal(resp)
	if err != nil {
		logx.WithContext(ctx).Errorf("realtime: marshal response: %v", err)
		return
	}

	c.svcCtx.ChannelManager.Send(strconv.FormatInt(req.SenderId, 10), payload)
	if req.ReceiverId != nil {
		c.svcCtx.ChannelManager.Send(strconv.FormatInt(*req.ReceiverId, 10), payload)
	}
}

func (c *Message) group(ctx context.Context, req *types.MessageRequest) {
	members, err := c.svcCtx.UserRpc.GetGroupMemberIds(ctx, &userrpc.GetGroupMemberIdsReq{
		SessionId: req.SessionId,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("realtime: get group members: %v", err)
		return
	}
	sender, err := c.svcCtx.UserRpc.GetUserInfo(ctx, &userrpc.GetUserInfoReq{
		UserId: req.SenderId,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("realtime: get sender info: %v", err)
		return
	}
	role, err := c.svcCtx.UserRpc.GetUserSessionRole(ctx, &userrpc.GetUserSessionRoleReq{
		SessionId: req.SessionId,
		UserId:    req.SenderId,
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("realtime: get sender role: %v", err)
		return
	}

	resp := responseof(req)
	resp.Nickname = sender.Nickname
	resp.Avatar = sender.Avatar
	roleValue := int(role.Role)
	resp.Role = &roleValue

	payload, err := json.Marshal(resp)
	if err != nil {
		logx.WithContext(ctx).Errorf("realtime: marshal group response: %v", err)
		return
	}

	c.svcCtx.ChannelManager.Send(strconv.FormatInt(req.SenderId, 10), payload)
	for _, memberID := range members.UserIds {
		if memberID == req.SenderId {
			continue
		}
		c.svcCtx.ChannelManager.Send(strconv.FormatInt(memberID, 10), payload)
	}
}

func responseof(req *types.MessageRequest) *types.MessageResponse {
	created := ""
	if req.CreatedTime != nil {
		loc, _ := time.LoadLocation("Asia/Shanghai")
		created = req.CreatedTime.In(loc).Format("2006-01-02 15:04:05")
	}
	return &types.MessageResponse{
		SessionId:       req.SessionId,
		SenderId:        req.SenderId,
		ReceiverId:      req.ReceiverId,
		Type:            req.Type,
		SessionType:     req.SessionType,
		Body:            req.Body,
		CreatedTime:     created,
		MessageId:       req.MessageId,
		ClientMessageId: req.ClientMessageId,
	}
}
