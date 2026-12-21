package money

import (
	"fmt"
	"math/big"

	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
)

// YuanToFen 解析以元为单位的金额，并返回以分为单位的值。
func YuanToFen(yuan string) (int64, error) {
	value, _, err := big.ParseFloat(yuan, 10, 64, big.ToNearestEven)
	if err != nil {
		return 0, err
	}
	fen := new(big.Float).Mul(value, new(big.Float).SetInt64(constants.YuanToFenMultiplier))
	result, _ := fen.Int64()
	return result, nil
}

// FenToYuan 把以分为单位的金额格式化为含两位小数的元字符串。
func FenToYuan(fen int64) string {
	return fmt.Sprintf("%.2f", float64(fen)/constants.YuanToFenMultiplier)
}
