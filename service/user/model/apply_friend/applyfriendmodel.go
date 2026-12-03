package apply_friend

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ApplyFriendModel = (*customApplyFriendModel)(nil)

type (
	// ApplyFriendModel is an interface to be customized, add more methods here,
	// and implement the added methods in customApplyFriendModel.
	ApplyFriendModel interface {
		applyFriendModel
		withSession(session sqlx.Session) ApplyFriendModel
	}

	customApplyFriendModel struct {
		*defaultApplyFriendModel
	}
)

// NewApplyFriendModel returns a model for the database table.
func NewApplyFriendModel(conn sqlx.SqlConn) ApplyFriendModel {
	return &customApplyFriendModel{
		defaultApplyFriendModel: newApplyFriendModel(conn),
	}
}

func (m *customApplyFriendModel) withSession(session sqlx.Session) ApplyFriendModel {
	return NewApplyFriendModel(sqlx.NewSqlConnFromSession(session))
}
