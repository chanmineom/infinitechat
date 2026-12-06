// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"fmt"

	"github.com/chanmineom/infinitechat/common/errorx"
	commontypes "github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/shopspring/decimal"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBalanceDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetBalanceDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBalanceDetailLogic {
	return &GetBalanceDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetBalanceDetailLogic) GetBalanceDetail(req *types.GetBalanceDetailReq) (resp *types.GetBalanceDetailResp, err error) {
	pageNum, pageSize := int(req.PageNum), int(req.PageSize)

	total, err := l.svcCtx.BalanceLogModel.CountByUserId(l.ctx, req.UserId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	items := make([]types.BalanceLogItem, 0)
	if total > 0 {
		userName := ""
		if u, err := l.svcCtx.UserModel.FindOne(l.ctx, req.UserId); err == nil && u != nil {
			userName = u.Nickname
		}

		logs, err := l.svcCtx.BalanceLogModel.FindPageByUserId(l.ctx, req.UserId, pageNum, pageSize)
		if err != nil {
			return nil, errorx.WithCause(errorx.ErrSystem, err)
		}
		for _, entry := range logs {
			items = append(items, types.BalanceLogItem{
				UserName: userName,
				Type:     int32(entry.Type),
				Amount:   decimal.NewFromInt(entry.Amount).Div(decimal.NewFromInt(100)).Round(2).String(),
				Time: fmt.Sprintf("%04d年%02d月%02d日 %02d:%02d", entry.CreatedTime.Year(),
					entry.CreatedTime.Month(), entry.CreatedTime.Day(),
					entry.CreatedTime.Hour(), entry.CreatedTime.Minute()),
			})
		}
	}

	page := commontypes.NewPage(items, total, pageNum, pageSize)
	return &types.GetBalanceDetailResp{
		List:        page.List,
		Total:       page.Total,
		PageSize:    page.PageSize,
		PageNum:     page.PageNum,
		Pages:       page.Pages,
		HasNext:     page.HasNext,
		HasPrevious: page.HasPrevious,
	}, nil
}
