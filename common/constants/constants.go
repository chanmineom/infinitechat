// constants 包存放跨服务的常量。
package constants

// Kafka topics.
const (
	KafkaTopicMessageStore      = "store-topic"
	KafkaTopicMessagePush       = "message-topic"
	KafkaTopicSystemNotify      = "system-notification-topic"
	KafkaTopicNotificationStore = "store-notification-topic"
)

// Redis keys.
const (
	RedisWsServerUri         = "wsServerUri"
	RedisAccessTokenPrefix   = "access_token:"
	RedisRefreshTokenPrefix  = "refresh_token:"
	RedisUserRefreshTokenKey = "user:refresh:"
)

// WebSocket.
const (
	WsServiceUri = "/ws/chat"
)

// Limits.
const (
	LimitMessageCount = 30
	SevenDaysMillis   = int64(7 * 24 * 3600 * 1000)
)
