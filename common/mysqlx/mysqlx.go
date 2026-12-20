package mysqlx

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

// IsDuplicateKey 判断错误是否为唯一键冲突（MySQL 1062）。
func IsDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
