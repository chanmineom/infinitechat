// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"
	"errors"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/chanmineom/infinitechat/service/user/model/apply_friend"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type SendFriendRequestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendFriendRequestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendFriendRequestLogic {
	return &SendFriendRequestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendFriendRequestLogic) SendFriendRequest(req *types.SendFriendRequestReq) (resp bool, err error) {
	senderID, err := parseID(req.UserId)
	if err != nil {
		return false, err
	}
	receiverID, err := parseID(req.ReceiveUserId)
	if err != nil {
		return false, err
	}
	if senderID == receiverID {
		return false, errorx.WithMsg(errorx.ErrParams, "不能添加自己为好友")
	}

	sender, err := l.svcCtx.UserModel.FindOne(l.ctx, senderID)
	if err != nil {
		return false, errorx.WithMsg(errorx.ErrNotFound, "发送者用户不存在")
	}
	if _, err := l.svcCtx.UserModel.FindOne(l.ctx, receiverID); err != nil {
		return false, errorx.WithMsg(errorx.ErrNotFound, "接收者用户不存在")
	}

	relation, err := l.svcCtx.FriendModel.FindOneByUserIdFriendId(l.ctx, senderID, receiverID)
	if err == nil && relation != nil {
		return false, errorx.WithMsg(errorx.ErrOperation, "已经是好友关系")
	}

	existing, err := l.svcCtx.ApplyFriendModel.FindOneBySenderIdReceiverId(l.ctx, senderID, receiverID)
	switch {
	case err == nil && existing != nil:
		return l.updateApplication(existing, req.Msg, sender.Nickname, sender.Avatar)
	case err != nil && !errors.Is(err, sqlx.ErrNotFound):
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	now := time.Now()
	newApply := &apply_friend.ApplyFriend{
		ApplyFriendId: idgen.Next(),
		SenderId:      senderID,
		ReceiverId:    receiverID,
		Message:       req.Msg,
		Status:        constants.ApplicationUnread,
		CreatedTime:   now,
		UpdatedTime:   now,
	}
	if _, err := l.svcCtx.ApplyFriendModel.Insert(l.ctx, newApply); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	l.notify(senderID, receiverID, sender.Nickname, sender.Avatar, req.Msg)
	l.pushExpiration(newApply.ApplyFriendId)

	return true, nil
}

func (l *SendFriendRequestLogic) updateApplication(existing *apply_friend.ApplyFriend, msg, nickname, avatar string) (bool, error) {
	if existing.Status != constants.ApplicationUnread && existing.Status != constants.ApplicationRead {
		return false, errorx.WithMsg(errorx.ErrOperation, "对方已处理过该申请")
	}

	existing.Message = msg
	existing.Status = constants.ApplicationUnread
	existing.UpdatedTime = time.Now()
	if err := l.svcCtx.ApplyFriendModel.Update(l.ctx, existing); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}

	l.notify(existing.SenderId, existing.ReceiverId, nickname, avatar, msg)
	l.pushExpiration(existing.ApplyFriendId)
	return true, nil
}

func (l *SendFriendRequestLogic) notify(senderID, receiverID int64, nickname, avatar, msg string) {
	go l.svcCtx.Notifier.NewApply(receiverID, senderID, nickname, avatar, msg)
}

func (l *SendFriendRequestLogic) pushExpiration(applyID int64) {
	if l.svcCtx.Kafka == nil {
		return
	}
	now := time.Now().UnixMilli()
	event := expirationEvent{
		ApplyFriendId: applyID,
		CreateTime:    now,
		ExpireTime:    now + constants.FriendRequestExpirationMillis,
	}
	go func() {
		_ = l.svcCtx.Kafka.Push(context.Background(), constants.KafkaFriendRequestExpirationTopic, event)
	}()
}

type expirationEvent struct {
	ApplyFriendId int64 `json:"applyFriendId"`
	CreateTime    int64 `json:"createTime"`
	ExpireTime    int64 `json:"expireTime"`
}
