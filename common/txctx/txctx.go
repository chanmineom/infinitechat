package txctx

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type txKey struct{}

// Session 返回存储在 ctx 中的事务会话，若不存在则返回 nil。
func Session(ctx context.Context) sqlx.Session {
	s, _ := ctx.Value(txKey{}).(sqlx.Session)
	return s
}

// WithTransaction 在事务中运行 fn。当 ctx 已携带会话时，会复用外层事务，从而保证嵌套用例的安全。
func WithTransaction(ctx context.Context, conn sqlx.SqlConn, fn func(ctx context.Context) error) error {
	if Session(ctx) != nil {
		return fn(ctx)
	}
	return conn.TransactCtx(ctx, func(ctx context.Context, s sqlx.Session) error {
		return runSafely(func() error {
			return fn(context.WithValue(ctx, txKey{}, s))
		})
	})
}

// runSafely 将 panic 转换为错误，以便事务回滚。
func runSafely(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("panic: %v", r)
			}
		}
	}()
	return fn()
}
