// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/chanmineom/infinitechat/common/errorx"
	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/auth"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/password"
	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/userx"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/api/internal/types"
	userModel "github.com/chanmineom/infinitechat/service/user/model/user"
	"github.com/chanmineom/infinitechat/service/user/model/user_balance"
	"github.com/go-sql-driver/mysql"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (resp *types.RegisterResp, err error) {
	account := strings.TrimSpace(req.Account)
	nickname := strings.TrimSpace(req.Nickname)

	switch {
	case constants.PhoneRegexp.MatchString(account), constants.EmailRegexp.MatchString(account):
	default:
		return nil, errorx.ErrPhoneEmail
	}
	if req.Password != req.ConfirmPassword {
		return nil, errorx.ErrPasswordMismatch
	}
	if len(req.Password) < 6 {
		return nil, errorx.WithMsg(errorx.ErrParams, "密码长度不能少于6位")
	}
	if nickname == "" {
		return nil, errorx.WithMsg(errorx.ErrParams, "昵称不能为空")
	}
	if err := verifyCaptcha(l.ctx, l.svcCtx, account, req.Code); err != nil {
		return nil, err
	}

	existing, err := userx.GetByAccount(l.ctx, l.svcCtx, account)
	if err != nil && !errors.Is(err, sqlx.ErrNotFound) {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}
	if existing != nil {
		return nil, errorx.ErrUserExists
	}

	now := time.Now()
	avatar := l.svcCtx.Config.Register.DefaultAvatar

	newUser := &userModel.User{
		UserId:      idgen.Next(),
		Password:    password.Hash(req.Password),
		Nickname:    nickname,
		Avatar:      avatar,
		Gender:      2, // 0 female, 1 male, 2 unknown
		State:       0,
		Role:        0,
		CreatedTime: now,
		UpdatedTime: now,
	}
	if constants.PhoneRegexp.MatchString(account) {
		newUser.Phone = sql.NullString{String: account, Valid: true}
	} else {
		newUser.Email = sql.NullString{String: account, Valid: true}
	}

	err = l.svcCtx.DB.TransactCtx(l.ctx, func(ctx context.Context, s sqlx.Session) error {
		if _, err := l.svcCtx.UserModel.InsertTx(ctx, newUser); err != nil {
			if isDuplicateKey(err) {
				return errorx.ErrUserExists
			}
			return errorx.WithCause(errorx.ErrSystem, err)
		}

		if _, err := l.svcCtx.UserBalanceModel.InsertTx(ctx, &user_balance.UserBalance{
			UserId:      newUser.UserId,
			Balance:     initialBalance(l.svcCtx.Config.Register.InitialBalance),
			CreatedTime: now,
			UpdatedTime: now,
		}); err != nil {
			return errorx.WithCause(errorx.ErrSystem, err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	tokens, err := auth.Issue(l.svcCtx, newUser.UserId)
	if err != nil {
		return nil, errorx.WithCause(errorx.ErrSystem, err)
	}

	return &types.RegisterResp{
		UserId:       newUser.UserId,
		Account:      accountOf(newUser),
		Nickname:     newUser.Nickname,
		Avatar:       newUser.Avatar,
		Gender:       int32(newUser.Gender),
		Description:  newUser.Description.String,
		Token:        tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		WsServerUri:  assignWsURI(l.ctx, l.svcCtx, newUser.UserId),
	}, nil
}

// func (l *RegisterLogic) addRobotFriend(ctx context.Context, newUser *userModel.User) error {
// 	robotID := l.svcCtx.Config.Register.RobotID
// 	if robotID <= 0 {
// 		return nil
// 	}
// 	robot, err := userx.GetByID(ctx, l.svcCtx, robotID)
// 	if err != nil {
// 		if errors.Is(err, sqlx.ErrNotFound) {
// 			l.Errorf("robot user %d not found, skip adding friend", robotID)
// 			return nil
// 		}
// 		return errorx.WithCause(errorx.ErrSystem, err)
// 	}
// 	if _, err := friendx.AddFriend(ctx, l.svcCtx, newUser, robot.UserId); err != nil {
// 		return err
// 	}
// 	return nil
// }

func isDuplicateKey(err error) bool {
	var myErr *mysql.MySQLError
	return errors.As(err, &myErr) && myErr.Number == 1062
}

func initialBalance(configured int64) int64 {
	if configured > 0 {
		return configured
	}
	return 100000
}
