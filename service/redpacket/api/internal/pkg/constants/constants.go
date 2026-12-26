package constants

import "fmt"

// Kafka topics.
const (
	TopicRedpacketCreation   = "redpacket-creation-topic"
	TopicRedpacketReceive    = "topic-redpacket-receive"
	TopicRedpacketCompleted  = "topic-redpacket-completed"
	TopicRedpacketExpiration = "redpacket-expiration-topic"
)

// AllKafkaTopics lists every topic used by the service.
func AllKafkaTopics() []string {
	return []string{
		TopicRedpacketCreation, TopicRedpacketReceive,
		TopicRedpacketCompleted, TopicRedpacketExpiration,
	}
}

// Red packet status.
const (
	StatusNotCompleted = 0
	StatusCompleted    = 1
	StatusExpired      = 2
	StatusNotExist     = -1
)

// Red packet types.
const (
	TypeNormal = 0
	TypeRandom = 1
)

// Timing.
const (
	ExpireTimeMs          = 24 * 60 * 60 * 1000
	RedisCacheExpireHours = 25
)

// Money limits.
const (
	MaxSingleAmountYuan = 200
	YuanToFenMultiplier = 100
)

// Lua result codes.
const (
	AlreadyReceived            = -1
	EmptyPool                  = -2
	CompletionFlagNotCompleted = 0
	CompletionFlagCompleted    = 1
)

// Balance log types.
const (
	BalanceLogTypeSend    = 0
	BalanceLogTypeReceive = 1
	BalanceLogTypeRefund  = 2
)

// Session types: aligned with realtime/user service (0 = single, 1 = group).
const (
	SessionTypeSingle = 0
	SessionTypeGroup  = 1
)

// Redis keys.
const (
	PoolTemplate           = "redpacket:%d:pool"
	RecordsTemplate        = "redpacket:%d:records"
	ExpireZSet             = "redpacket-expire-zset"
	PreventDuplicatePrefix = "prevent:duplicate:"
)

// GetPoolKey 返回红包对应的 Redis list 键。
func GetPoolKey(redPacketID int64) string {
	return fmt.Sprintf(PoolTemplate, redPacketID)
}

// GetRecordsKey 返回领取记录对应的 Redis hash 键。
func GetRecordsKey(redPacketID int64) string {
	return fmt.Sprintf(RecordsTemplate, redPacketID)
}

// IsValidType 报告该红包类型是否受支持。
func IsValidType(redPacketType int) bool {
	return redPacketType == TypeNormal || redPacketType == TypeRandom
}

// IsCompleted 判断完成标记是否表示红包已领完。
func IsCompleted(flag int64) bool {
	return flag == CompletionFlagCompleted
}
