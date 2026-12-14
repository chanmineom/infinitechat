package logic

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/service/user/rpc/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	friendStatusCachePrefix = "msg:validate:friend:status:"
	friendStatusCacheTTL    = 120
)

type ValidateSingleMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewValidateSingleMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ValidateSingleMessageLogic {
	return &ValidateSingleMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ValidateSingleMessageLogic) ValidateSingleMessage(in *user.ValidateSingleMessageReq) (*user.ValidateSingleMessageResp, error) {
	sender, err := l.svcCtx.UserModel.FindOne(l.ctx, in.SenderId)
	if err != nil || sender == nil || sender.State != 0 {
		return &user.ValidateSingleMessageResp{
			Allowed:      false,
			RejectReason: "SENDER_DISABLED",
			ErrorCode:    91006,
		}, nil
	}

	receiver, err := l.svcCtx.UserModel.FindOne(l.ctx, in.ReceiverId)
	if err != nil || receiver == nil || receiver.State != 0 {
		return &user.ValidateSingleMessageResp{
			Allowed:      false,
			RejectReason: "RECEIVER_DISABLED",
			ErrorCode:    91007,
		}, nil
	}

	senderStatus := l.friendStatus(in.SenderId, in.ReceiverId)
	if senderStatus < 0 {
		return &user.ValidateSingleMessageResp{Allowed: false, RejectReason: "NOT_FRIEND", ErrorCode: 91002}, nil
	}
	if senderStatus == 2 {
		return &user.ValidateSingleMessageResp{Allowed: false, RejectReason: "FRIEND_DELETED", ErrorCode: 91004}, nil
	}

	receiverStatus := l.friendStatus(in.ReceiverId, in.SenderId)
	if receiverStatus < 0 {
		return &user.ValidateSingleMessageResp{Allowed: false, RejectReason: "NOT_FRIEND", ErrorCode: 91002}, nil
	}
	if receiverStatus == 1 {
		return &user.ValidateSingleMessageResp{Allowed: false, RejectReason: "BLOCKED_BY_RECEIVER", ErrorCode: 91003}, nil
	}

	return &user.ValidateSingleMessageResp{Allowed: true}, nil
}

// friendStatus returns 0 friend, 1 blocked, 2 deleted, -1 not friend.
func (l *ValidateSingleMessageLogic) friendStatus(userID, friendID int64) int64 {
	key := friendStatusCachePrefix + strconv.FormatInt(userID, 10) + ":" + strconv.FormatInt(friendID, 10)

	if val, err := l.svcCtx.Redis.Get(key); err == nil && val != "" {
		status, _ := strconv.ParseInt(val, 10, 64)
		return status
	}

	rel, err := l.svcCtx.FriendModel.FindOneByUserIdFriendId(l.ctx, userID, friendID)
	status := int64(-1)
	if err == nil && rel != nil {
		status = rel.Status
	}
	_ = l.svcCtx.Redis.Setex(key, strconv.FormatInt(status, 10), friendStatusCacheTTL)
	return status
}
