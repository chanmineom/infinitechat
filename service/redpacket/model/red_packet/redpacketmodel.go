package red_packet

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/chanmineom/infinitechat/common/txctx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RedPacketModel = (*customRedPacketModel)(nil)

type (
	// RedPacketModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRedPacketModel.
	RedPacketModel interface {
		redPacketModel
		InsertTx(ctx context.Context, data *RedPacket) (sql.Result, error)
	}

	customRedPacketModel struct {
		*defaultRedPacketModel
	}
)

// NewRedPacketModel returns a model for the database table.
func NewRedPacketModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) RedPacketModel {
	return &customRedPacketModel{
		defaultRedPacketModel: newRedPacketModel(conn, c, opts...),
	}
}

func (m *customRedPacketModel) InsertTx(ctx context.Context, data *RedPacket) (sql.Result, error) {
	if session := txctx.Session(ctx); session != nil {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, redPacketRowsExpectAutoSet)
		return session.ExecCtx(ctx, query, data.RedPacketId, data.SenderId, data.SessionId,
			data.SessionType, data.RedPacketWrapperText, data.RedPacketType,
			data.TotalAmount, data.TotalCount, data.Status, data.CreatedTime, data.UpdatedTime)
	}
	return m.Insert(ctx, data)
}
