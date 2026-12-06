// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"errors"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	"github.com/shopspring/decimal"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type GetUserBalanceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserBalanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserBalanceLogic {
	return &GetUserBalanceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserBalanceLogic) GetUserBalance(req *types.GetUserBalanceReq) (resp *types.GetUserBalanceResp, err error) {
	balance, err := l.svcCtx.UserBalanceModel.FindOne(l.ctx, req.UserId)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, errorx.WithMsg(errorx.ErrNotFound, "用户余额记录不存在")
		}
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	return &types.GetUserBalanceResp{
		Balance: decimal.NewFromInt(balance.Balance).Div(decimal.NewFromInt(100)).Round(2).String(),
	}, nil
}
