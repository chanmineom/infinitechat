// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package group

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/chanmineom/infinitechat/service/user/model/user_session"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetGroupMembersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetGroupMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupMembersLogic {
	return &GetGroupMembersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetGroupMembersLogic) GetGroupMembers(req *types.GetGroupMembersReq) (resp *types.GetGroupMembersResp, err error) {
	if req.SessionId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "会话ID不能为空")
	}

	var total int64
	if err := l.svcCtx.DB.QueryRowCtx(l.ctx, &total, "select count(*) from `user_session` where `session_id` = ? and `status` = 0", req.SessionId); err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	if total == 0 {
		return memberPage(nil, total, req.PageNum, req.PageSize), nil
	}

	offset := (req.PageNum - 1) * req.PageSize
	var sessions []user_session.UserSession
	if err := l.svcCtx.DB.QueryRowsCtx(l.ctx, &sessions, "select `id`, `user_id`,`session_id`,`role`,`status`,`created_time`,`updated_time` from `user_session` where `session_id` = ? and `status` = 0 order by `role` asc, `created_time` asc limit ?, ?", req.SessionId, offset, req.PageSize); err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	items := make([]types.GroupMemberItem, 0, len(sessions))
	for _, us := range sessions {
		u, err := l.svcCtx.UserModel.FindOne(l.ctx, us.UserId)
		if err != nil || u == nil {
			continue
		}
		items = append(items, types.GroupMemberItem{
			UserId:   strconv.FormatInt(u.UserId, 10),
			Nickname: u.Nickname,
			Avatar:   u.Avatar,
			Role:     us.Role,
		})
	}

	return memberPage(items, total, req.PageNum, req.PageSize), nil
}

func memberPage(items []types.GroupMemberItem, total int64, pageNum, pageSize int32) *types.GetGroupMembersResp {
	if items == nil {
		items = []types.GroupMemberItem{}
	}
	pages := int64(0)
	if pageSize > 0 {
		pages = (total + int64(pageSize) - 1) / int64(pageSize)
	}
	return &types.GetGroupMembersResp{
		List:        items,
		Total:       total,
		PageSize:    int64(pageSize),
		PageNum:     int64(pageNum),
		Pages:       pages,
		HasNext:     int64(pageNum) < pages,
		HasPrevious: pageNum > 1,
	}
}
