// Package friendx 封装了“添加好友”这一单一用例，
// 由注册流程和通过好友申请流程共用。
package friendx

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/model/friend"
	"github.com/chanmineom/infinitechat/service/user/model/session"
	"github.com/chanmineom/infinitechat/service/user/model/user"
	"github.com/chanmineom/infinitechat/service/user/model/user_session"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Result 描述已创建的会话。
type Result struct {
	UserID      int64
	SessionID   int64
	SessionType int32
	SessionName string
	Avatar      string
}

// AddFriend 在同一个事务内创建双向好友关系、会话以及双方各自的 user session 记录。
// 若 ctx 已携带外层事务，则复用该事务。通知在事务提交之后才发送。
func AddFriend(ctx context.Context, c *svc.ServiceContext, recipient *user.User, friendID int64) (*Result, error) {
	if friendID <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "好友申请的发起者用户ID不存在")
	}
	if recipient == nil || recipient.UserId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "好友申请的接收者用户ID不存在")
	}

	applicant, err := c.UserModel.FindOne(ctx, friendID)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, errorx.ErrUserNotFound
		}
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	relation, err := c.FriendModel.FindOneByUserIdFriendId(ctx, recipient.UserId, friendID)
	if err != nil && !errors.Is(err, friend.ErrNotFound) {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	if relation != nil {
		return nil, errorx.WithMsg(errorx.ErrOperation, "已经是好友关系")
	}

	sessionID := idgen.Next()
	now := time.Now()

	err = txctx.WithTransaction(ctx, c.DB, func(ctx context.Context) error {
		rows := []*friend.Friend{
			{UserId: recipient.UserId, FriendId: friendID, Status: constants.FriendStatusNormal, CreatedTime: now, UpdatedTime: now},
			{UserId: friendID, FriendId: recipient.UserId, Status: constants.FriendStatusNormal, CreatedTime: now, UpdatedTime: now},
		}
		for _, row := range rows {
			if _, err := c.FriendModel.InsertTx(ctx, row); err != nil {
				return err
			}
		}

		if _, err := c.SessionModel.InsertTx(ctx, &session.Session{
			SessionId:   sessionID,
			Name:        "",
			Type:        constants.SessionTypeSingle,
			Status:      constants.StatusOK,
			CreatedTime: now,
			UpdatedTime: now,
		}); err != nil {
			return err
		}

		for _, uid := range []int64{recipient.UserId, friendID} {
			if _, err := c.UserSessionModel.InsertTx(ctx, &user_session.UserSession{
				UserId:      uid,
				SessionId:   sessionID,
				Role:        constants.UserRoleNormal,
				Status:      constants.StatusOK,
				CreatedTime: now,
				UpdatedTime: now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, fmt.Errorf("add friend: %w", err))
	}

	c.Notifier.NewSession(
		recipient.UserId,
		friendID,
		sessionID,
		constants.SessionTypeSingle,
		recipient.Nickname,
		recipient.Avatar,
	)

	return &Result{
		UserID:      applicant.UserId,
		SessionID:   sessionID,
		SessionType: constants.SessionTypeSingle,
		SessionName: applicant.Nickname,
		Avatar:      applicant.Avatar,
	}, nil
}
