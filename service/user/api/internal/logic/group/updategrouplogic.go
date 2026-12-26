package group

import (
	"context"
	"strings"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateGroupLogic {
	return &UpdateGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateGroupLogic) UpdateGroup(req *types.UpdateGroupReq) (resp bool, err error) {
	sess, err := mustGroup(l.ctx, l.svcCtx, req.SessionId)
	if err != nil {
		return false, err
	}
	operator, err := mustMember(l.ctx, l.svcCtx, req.SessionId, req.OperatorId)
	if err != nil {
		return false, err
	}
	if operator.Role != constants.RoleGroupOwner && operator.Role != constants.RoleGroupAdmin {
		return false, errorx.WithMsg(errorx.ErrNoAuth, "只有群主或管理员可以修改群资料")
	}

	name := strings.TrimSpace(req.Name)
	avatar := strings.TrimSpace(req.Avatar)
	if name == "" && avatar == "" {
		return false, errorx.WithMsg(errorx.ErrParams, "群名称和群头像不能同时为空")
	}
	if len([]rune(name)) > 64 {
		return false, errorx.WithMsg(errorx.ErrParams, "群名称最多64个字符")
	}
	if name != "" {
		sess.Name = name
	}
	if avatar != "" {
		sess.Avatar = avatar
	}
	sess.UpdatedTime = time.Now()
	if err := l.svcCtx.SessionModel.Update(l.ctx, sess); err != nil {
		return false, errorx.WithCause(errorx.ErrSystem, err)
	}
	return true, nil
}
