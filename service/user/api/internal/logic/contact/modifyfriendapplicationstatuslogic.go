// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"
	"errors"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/friendx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ModifyFriendApplicationStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewModifyFriendApplicationStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ModifyFriendApplicationStatusLogic {
	return &ModifyFriendApplicationStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// accepted：返回包含 session 与申请人信息的对象
// rejected / read：返回 true
func (l *ModifyFriendApplicationStatusLogic) ModifyFriendApplicationStatus(req *types.ModifyFriendApplicationStatusReq) (resp any, err error) {
	receiverID, err := parseID(req.UserId)
	if err != nil {
		return nil, err
	}
	status, err := strconv.ParseInt(req.Status, 10, 64)
	if err != nil {
		return nil, errorx.WithMsg(errorx.ErrParams, "状态值格式错误")
	}
	if len(req.ReceiveuserIds) == 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "发送者ID列表不能为空")
	}

	senderIDs := make([]int64, 0, len(req.ReceiveuserIds))
	for _, raw := range req.ReceiveuserIds {
		id, err := parseID(raw)
		if err != nil {
			return nil, err
		}
		senderIDs = append(senderIDs, id)
	}

	switch status {
	case constants.ApplicationAccepted:
		return l.accept(receiverID, senderIDs[0])
	case constants.ApplicationRejected:
		if _, err := l.svcCtx.ApplyFriendModel.UpdateStatusBySenderIdsAndReceiverId(
			l.ctx, receiverID, senderIDs, constants.ApplicationUnread, constants.ApplicationRejected,
		); err != nil {
			return nil, errorx.WithCause(errorx.ErrSystem, err)
		}
		return true, nil
	case constants.ApplicationRead:
		if _, err := l.svcCtx.ApplyFriendModel.UpdateStatusBySenderIdsAndReceiverId(
			l.ctx, receiverID, senderIDs, constants.ApplicationUnread, constants.ApplicationRead,
		); err != nil {
			return nil, errorx.WithCause(errorx.ErrSystem, err)
		}
		return true, nil
	default:
		return nil, errorx.WithMsg(errorx.ErrParams, "不允许修改为该状态值")
	}
}

func (l *ModifyFriendApplicationStatusLogic) accept(receiverID, senderID int64) (any, error) {
	record, err := l.svcCtx.ApplyFriendModel.FindOneBySenderIdReceiverId(l.ctx, senderID, receiverID)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, errorx.WithMsg(errorx.ErrNotFound, "好友申请不存在")
		}
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	if record.Status != constants.ApplicationUnread && record.Status != constants.ApplicationRead {
		return nil, errorx.WithMsg(errorx.ErrOperation, "该申请不可被处理")
	}

	record.Status = constants.ApplicationAccepted
	if err := l.svcCtx.ApplyFriendModel.Update(l.ctx, record); err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	receiver, err := l.svcCtx.UserModel.FindOne(l.ctx, receiverID)
	if err != nil {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "接收者用户不存在")
	}

	result, err := friendx.AddFriend(l.ctx, l.svcCtx, receiver, senderID)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"userId":      strconv.FormatInt(result.UserID, 10),
		"sessionId":   strconv.FormatInt(result.SessionID, 10),
		"sessionType": result.SessionType,
		"sessionName": result.SessionName,
		"avatar":      result.Avatar,
	}, nil
}
