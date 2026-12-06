// constants 包存放跨服务的常量。
package constants

// Kafka topics.
const (
	KafkaTopicMessageStore      = "store-topic"
	KafkaTopicMessagePush       = "message-topic"
	KafkaTopicSystemNotify      = "system-notification-topic"
	KafkaTopicNotificationStore = "store-notification-topic"
)

// WebSocket.
const (
	WsServiceUri = "/ws/chat"
)
