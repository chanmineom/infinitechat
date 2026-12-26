// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package group

import (
	"context"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/chanmineom/infinitechat/service/user/model/user_session"

	"github.com/zeromicro/go-zero/core/logx"
)

type InviteGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInviteGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InviteGroupLogic {
	return &InviteGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InviteGroupLogic) InviteGroup(req *types.InviteGroupReq) (resp *types.InviteGroupResp, err error) {
	if req.SessionId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "会话ID不能为空")
	}
	if req.InviterId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "邀请人ID不能为空")
	}
	if len(req.InviteeIds) == 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "被邀请人ID列表不能为空")
	}

	sess, err := mustGroup(l.ctx, l.svcCtx, req.SessionId)
	if err != nil {
		return nil, err
	}
	if _, err := mustMember(l.ctx, l.svcCtx, req.SessionId, req.InviterId); err != nil {
		return nil, err
	}

	validIDs := filterFriends(l.ctx, l.svcCtx, req.InviterId, req.InviteeIds, nil)
	var failedIDs []int64
	validIDs = filterExistingMembers(l.ctx, l.svcCtx, req.SessionId, validIDs, &failedIDs)
	if len(validIDs) == 0 {
		return nil, errorx.WithMsg(errorx.ErrOperation, "没有有效的好友可加入群聊")
	}

	successIDs := make([]int64, 0, len(validIDs))
	now := time.Now()
	for _, uid := range validIDs {
		_, err := l.svcCtx.UserSessionModel.Insert(l.ctx, &user_session.UserSession{
			UserId:      uid,
			SessionId:   req.SessionId,
			Role:        constants.RoleGroupMember,
			Status:      constants.StatusOK,
			CreatedTime: now,
			UpdatedTime: now,
		})
		if err != nil {
			failedIDs = append(failedIDs, uid)
			continue
		}
		successIDs = append(successIDs, uid)
		go l.svcCtx.Notifier.GroupNewSession(uid, req.SessionId, sess.Name, sess.Avatar, req.InviterId, 0)
	}

	return &types.InviteGroupResp{
		SuccessIds: successIDs,
		FailedIds:  failedIDs,
	}, nil
}
