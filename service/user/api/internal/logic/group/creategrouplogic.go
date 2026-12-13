// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package group

import (
	"context"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/chanmineom/infinitechat/service/user/model/session"
	"github.com/chanmineom/infinitechat/service/user/model/user_session"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateGroupLogic {
	return &CreateGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateGroupLogic) CreateGroup(req *types.CreateGroupReq) (resp *types.CreateGroupResp, err error) {
	if req.CreatorId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "创建者ID不能为空")
	}
	if len(req.MemberIds) == 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "成员ID列表不能为空")
	}

	creator, err := l.svcCtx.UserModel.FindOne(l.ctx, req.CreatorId)
	if err != nil || creator.State != 0 {
		return nil, errorx.WithMsg(errorx.ErrNotFound, "用户不存在或状态异常")
	}

	var failedIDs []string
	validIDs := filterFriends(l.ctx, l.svcCtx, req.CreatorId, req.MemberIds, &failedIDs)
	if len(validIDs) == 0 {
		return nil, errorx.WithMsg(errorx.ErrOperation, "没有有效的好友可加入群聊")
	}

	sessionID := idgen.Next()
	name := groupName(l.ctx, l.svcCtx, req.CreatorId, validIDs)
	memberCount := len(validIDs) + 1
	now := time.Now()

	err = txctx.WithTransaction(l.ctx, l.svcCtx.DB, func(ctx context.Context) error {
		if _, err := l.svcCtx.SessionModel.InsertTx(ctx, &session.Session{
			SessionId:   sessionID,
			Name:        name,
			Type:        constants.SessionTypeGroup,
			Status:      constants.StatusOK,
			Avatar:      constants.DefaultGroupAvatar,
			CreatedTime: now,
			UpdatedTime: now,
		}); err != nil {
			return err
		}

		members := append([]int64{req.CreatorId}, validIDs...)
		for i, uid := range members {
			role := int64(constants.RoleGroupMember)
			if i == 0 {
				role = constants.RoleGroupOwner
			}
			if _, err := l.svcCtx.UserSessionModel.InsertTx(ctx, &user_session.UserSession{
				UserId:      uid,
				SessionId:   sessionID,
				Role:        role,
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
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	for _, uid := range validIDs {
		go l.svcCtx.Notifier.GroupNewSession(uid, sessionID, name, constants.DefaultGroupAvatar, req.CreatorId, memberCount)
	}

	return &types.CreateGroupResp{
		SessionId:       formatID(sessionID),
		SessionName:     name,
		SessionType:     constants.SessionTypeGroup,
		Avatar:          constants.DefaultGroupAvatar,
		CreatorId:       formatID(req.CreatorId),
		MembersCount:    memberCount,
		FailedMemberIds: failedIDs,
	}, nil
}
