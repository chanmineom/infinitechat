// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package group

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type KickGroupMembersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewKickGroupMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *KickGroupMembersLogic {
	return &KickGroupMembersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *KickGroupMembersLogic) KickGroupMembers(req *types.KickGroupMembersReq) (resp *types.KickGroupMembersResp, err error) {
	sessionID, err := parseSessionID(req.SessionId)
	if err != nil {
		return nil, err
	}
	if req.OperatorId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "操作者ID不能为空")
	}
	if _, err := mustGroup(l.ctx, l.svcCtx, sessionID); err != nil {
		return nil, err
	}

	operator, err := mustMember(l.ctx, l.svcCtx, sessionID, req.OperatorId)
	if err != nil {
		return nil, err
	}

	successIDs := make([]string, 0, len(req.MemberIds))
	for _, memberID := range req.MemberIds {
		if memberID == req.OperatorId {
			continue
		}
		target, err := l.svcCtx.UserSessionModel.FindOneByUserIdSessionId(l.ctx, memberID, sessionID)
		if err != nil || target == nil {
			continue
		}
		allowed := (operator.Role == constants.RoleGroupOwner) || (operator.Role == constants.RoleGroupAdmin && target.Role == constants.RoleGroupMember)
		if !allowed {
			continue
		}
		if err := l.svcCtx.UserSessionModel.DeleteByUserIdSessionIdTx(l.ctx, memberID, sessionID); err != nil {
			continue
		}
		successIDs = append(successIDs, strconv.FormatInt(memberID, 10))
	}

	if len(successIDs) > 0 {
		kicked := make([]int64, 0, len(successIDs))
		for _, raw := range successIDs {
			id, _ := strconv.ParseInt(raw, 10, 64)
			kicked = append(kicked, id)
		}
		for _, uid := range kicked {
			go l.svcCtx.Notifier.GroupKick(uid, sessionID, req.OperatorId, kicked)
		}
	}

	return &types.KickGroupMembersResp{
		SuccessIds: successIDs,
	}, nil
}
