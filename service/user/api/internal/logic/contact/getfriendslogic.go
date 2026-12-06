// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"
	"strconv"
	"strings"

	"github.com/chanmineom/infinitechat/common/errorx"
	commontypes "github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFriendsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendsLogic {
	return &GetFriendsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFriendsLogic) GetFriends(req *types.GetFriendsReq) (resp *types.GetFriendsResp, err error) {
	uid, err := parseID(req.UserId)
	if err != nil {
		return nil, err
	}

	relations, err := l.svcCtx.FriendModel.FindListByUserId(l.ctx, uid)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	if len(relations) == 0 {
		return friendPage(nil, req.PageNum, req.PageSize), nil
	}

	items := make([]types.FriendItem, 0, len(relations))
	for _, rel := range relations {
		u, err := l.svcCtx.UserModel.FindOne(l.ctx, rel.FriendId)
		if err != nil || u == nil {
			continue
		}

		if req.Key != "" {
			phone := ""
			if u.Phone.Valid {
				phone = u.Phone.String
			}
			userID := strconv.FormatInt(u.UserId, 10)
			if !strings.Contains(u.Nickname, req.Key) &&
				!strings.Contains(phone, req.Key) &&
				!strings.Contains(userID, req.Key) {
				continue
			}
		}

		items = append(items, types.FriendItem{
			UserId:    strconv.FormatInt(u.UserId, 10),
			Nickname:  u.Nickname,
			Avatar:    u.Avatar,
			Signature: u.Description.String,
			Status:    rel.Status,
			SessionId: findSessionID(l.ctx, l.svcCtx, uid, rel.FriendId),
		})
	}

	return friendPage(items, req.PageNum, req.PageSize), nil
}

func friendPage(items []types.FriendItem, pageNum, pageSize int32) *types.GetFriendsResp {
	page := commontypes.NewPage(items, int64(len(items)), int(pageNum), int(pageSize))
	return &types.GetFriendsResp{
		List:        page.List,
		Total:       page.Total,
		PageSize:    page.PageSize,
		PageNum:     page.PageNum,
		Pages:       page.Pages,
		HasNext:     page.HasNext,
		HasPrevious: page.HasPrevious,
	}
}
