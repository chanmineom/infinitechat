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

type GetUserGroupsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserGroupsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserGroupsLogic {
	return &GetUserGroupsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserGroupsLogic) GetUserGroups(req *types.GetUserGroupsReq) (resp *types.GetUserGroupsResp, err error) {
	if req.UserId <= 0 {
		return nil, errorx.WithMsg(errorx.ErrParams, "用户ID不能为空")
	}

	var total int64
	const countQuery = `SELECT COUNT(*)
		FROM user_session us INNER JOIN session s ON us.session_id = s.session_id
		WHERE us.user_id = ? AND us.status = 0 AND s.type = 1`
	if err := l.svcCtx.DB.QueryRowCtx(l.ctx, &total, countQuery, req.UserId); err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	if total == 0 {
		return userGroupPage(nil, total, req.PageNum, req.PageSize), nil
	}

	offset := (req.PageNum - 1) * req.PageSize
	const query = `SELECT us.id, us.user_id, us.session_id, us.role, us.status, us.created_time, us.updated_time
		FROM user_session us INNER JOIN session s ON us.session_id = s.session_id
		WHERE us.user_id = ? AND us.status = 0 AND s.type = 1
		ORDER BY us.created_time DESC
		LIMIT ?, ?`
	var sessions []user_session.UserSession
	if err := l.svcCtx.DB.QueryRowsCtx(l.ctx, &sessions, query, req.UserId, offset, req.PageSize); err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	items := make([]types.UserGroupItem, 0, len(sessions))
	for _, us := range sessions {
		sess, err := l.svcCtx.SessionModel.FindOne(l.ctx, us.SessionId)
		if err != nil || sess == nil {
			continue
		}

		var ownerID int64
		_ = l.svcCtx.DB.QueryRowCtx(l.ctx, &ownerID,
			"select `user_id` from `user_session` where `session_id` = ? and `role` = 0 limit 1", us.SessionId)

		var memberCount int
		_ = l.svcCtx.DB.QueryRowCtx(l.ctx, &memberCount,
			"select count(*) from `user_session` where `session_id` = ? and `status` = 0", us.SessionId)

		creatorID := ""
		if ownerID > 0 {
			creatorID = strconv.FormatInt(ownerID, 10)
		}

		items = append(items, types.UserGroupItem{
			SessionId:   strconv.FormatInt(us.SessionId, 10),
			SessionName: sess.Name,
			Avatar:      sess.Avatar,
			CreatorId:   creatorID,
			Role:        us.Role,
			MemberCount: memberCount,
			CreatedTime: us.CreatedTime.Format("2006-01-02 15:04:05"),
		})
	}
	return userGroupPage(items, total, req.PageNum, req.PageSize), nil
}

func userGroupPage(items []types.UserGroupItem, total int64, pageNum, pageSize int32) *types.GetUserGroupsResp {
	if items == nil {
		items = []types.UserGroupItem{}
	}
	pages := int64(0)
	if pageSize > 0 {
		pages = (total + int64(pageSize) - 1) / int64(pageSize)
	}
	return &types.GetUserGroupsResp{
		List:        items,
		Total:       total,
		PageSize:    int64(pageSize),
		PageNum:     int64(pageNum),
		Pages:       pages,
		HasNext:     int64(pageNum) < pages,
		HasPrevious: pageNum > 1,
	}
}
