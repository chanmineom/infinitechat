package balance_log

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ BalanceLogModel = (*customBalanceLogModel)(nil)

type (
	// BalanceLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customBalanceLogModel.
	BalanceLogModel interface {
		balanceLogModel
		withSession(session sqlx.Session) BalanceLogModel
	}

	customBalanceLogModel struct {
		*defaultBalanceLogModel
	}
)

// NewBalanceLogModel returns a model for the database table.
func NewBalanceLogModel(conn sqlx.SqlConn) BalanceLogModel {
	return &customBalanceLogModel{
		defaultBalanceLogModel: newBalanceLogModel(conn),
	}
}

func (m *customBalanceLogModel) withSession(session sqlx.Session) BalanceLogModel {
	return NewBalanceLogModel(sqlx.NewSqlConnFromSession(session))
}
