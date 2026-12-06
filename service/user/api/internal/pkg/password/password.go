// password 包负责对用户密码进行哈希和校验。
package password

import (
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"

	"github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
)

// Hash 返回明文密码的存储表示。
func Hash(plain string) string {
	sum := md5.Sum([]byte(constants.PasswordSalt + plain))
	return hex.EncodeToString(sum[:])
}

// Verify 报告 plain 是否与存储的哈希匹配。
func Verify(plain, hash string) bool {
	return subtle.ConstantTimeCompare([]byte(Hash(plain)), []byte(hash)) == 1
}
