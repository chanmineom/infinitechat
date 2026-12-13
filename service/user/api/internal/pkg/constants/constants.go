// constants 包存放用户服务的常量。
package constants

import (
	"regexp"

	"github.com/chanmineom/infinitechat/common/constants"
)

var (
	PhoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)
	EmailRegexp = regexp.MustCompile(`^[a-zA-Z0-9_+&*-]+(?:\.[a-zA-Z0-9_+&*-]+)*@(?:[a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}$`)
)

const (
	PasswordSalt = "USER"

	LoginCodeEmailPrefix = "login_code_email:"
	LoginCodePhonePrefix = "login_code_phone:"
	SmsExpireSeconds     = 5 * 60
)

// 令牌存储键。
const (
	AccessTokenKeyPrefix      = "access_token:"
	RefreshTokenKeyPrefix     = "refresh_token:"
	UserRefreshTokenKeyPrefix = "user:refresh:"
)

// Session 类型。
const (
	SessionTypeSingle = 0
	SessionTypeGroup  = 1
	SessionTypeRobot  = 2
)

// Session / relation status.
const (
	StatusOK       = 0
	StatusDisabled = 1
	UserRoleNormal = 2
)

// Friend status.
const (
	FriendStatusNormal  = 0
	FriendStatusBlocked = 1
	FriendStatusDeleted = 2
	FriendStatusNone    = -1
)

// Friend application status.
const (
	ApplicationUnread   = 0
	ApplicationAccepted = 1
	ApplicationRejected = 2
	ApplicationRead     = 3
	ApplicationExpired  = 4
)

// System notification types.
const (
	TypeSystemNewApply        = 101
	TypeSystemNewSession      = 102
	TypeSystemNewGroupSession = 103
	TypeSystemGroupKick       = 104
)

// 归用户服务所有的 Kafka topic。
const (
	KafkaFriendRequestCreationTopic   = "friend-request-creation-topic"
	KafkaFriendRequestExpirationTopic = "friend-request-expiration-topic"
)

// FriendRequestExpirationMillis 为 24 小时。
const FriendRequestExpirationMillis = 24 * 60 * 60 * 1000

// RedisWsServerHashKey 缓存 userId -> websocket uri 的映射。
const RedisWsServerHashKey = "wsServerUri"

// FriendStatusCachePrefix 缓存发送消息的权限检查结果。
const FriendStatusCachePrefix = "msg:validate:friend:status:"

// AllKafkaTopics 列出用户服务发布或存储的所有 topic。
func AllKafkaTopics() []string {
	return []string{
		constants.KafkaTopicMessagePush,
		constants.KafkaTopicMessageStore,
		constants.KafkaTopicSystemNotify,
		constants.KafkaTopicNotificationStore,
		KafkaFriendRequestCreationTopic,
		KafkaFriendRequestExpirationTopic,
	}
}

// Group roles.
const (
	RoleGroupOwner  = 0
	RoleGroupAdmin  = 1
	RoleGroupMember = 2
)

// DefaultGroupAvatar is used when creating a group.
const DefaultGroupAvatar = "https://video.shanyangcode.com/image/default/A9C9C83CCCE043EC8253DB5D7545DCB4-6-2.png"