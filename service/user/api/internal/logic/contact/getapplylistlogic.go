// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package contact

import (
	"context"
	"strconv"

	"github.com/chanmineom/infinitechat/common/errorx"
	commontypes "github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetApplyListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetApplyListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetApplyListLogic {
	return &GetApplyListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetApplyListLogic) GetApplyList(req *types.GetApplyListReq) (resp *types.GetApplyListResp, err error) {
	records, total, err := l.svcCtx.ApplyFriendModel.FindPageByUserIdWithPagination(l.ctx, req.UserId, req.PageNum, req.PageSize)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	items := make([]types.ApplyItem, 0, len(records))
	for _, record := range records {
		item := types.ApplyItem{
			Msg:    record.Message,
			Status: record.Status,
			Time:   record.UpdatedTime.Format("2006-01-02 15:04:05"),
		}

		peerID := record.SenderId
		item.IsReceiver = 1
		if record.SenderId == req.UserId {
			peerID = record.ReceiverId
			item.IsReceiver = 0
		}
		if peer, err := l.svcCtx.UserModel.FindOne(l.ctx, peerID); err == nil && peer != nil {
			item.UserId = strconv.FormatInt(peer.UserId, 10)
			item.Nickname = peer.Nickname
			item.Avatar = peer.Avatar
		}
		items = append(items, item)
	}

	page := commontypes.NewPage(items, total, int(req.PageNum), int(req.PageSize))
	return &types.GetApplyListResp{
		List:        page.List,
		Total:       page.Total,
		PageSize:    page.PageSize,
		PageNum:     page.PageNum,
		Pages:       page.Pages,
		HasNext:     page.HasNext,
		HasPrevious: page.HasPrevious,
	}, nil
}
