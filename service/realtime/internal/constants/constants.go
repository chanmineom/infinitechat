// Package constants 存放实时服务的常量。
package constants

// Session types.
const (
	SessionTypeSingle = 0
	SessionTypeGroup  = 1
	SessionTypeRobot  = 2
)

// Heartbeat payloads.
const (
	HeartbeatPing = "ping"
	HeartbeatPong = "pong"
)

// MessageTypeError 标记通过 WebSocket 发送的错误帧。
const MessageTypeError = "ERROR"

// Error codes.
const (
	ErrorCodeParamsError       = 40000
	ErrorCodeSingleType        = 90000
	ErrorCodeGroupType         = 90001
	ErrorCodeValidationFailed  = 91001
	ErrorCodeNotFriend         = 91002
	ErrorCodeBlockedByReceiver = 91003
	ErrorCodeFriendDeleted     = 91004
	ErrorCodeNotGroupMember    = 91005
	ErrorCodeSenderDisabled    = 91006
	ErrorCodeReceiverDisabled  = 91007
	ErrorCodeServiceUnavail    = 91008
)

// ValidationErrorMessages 将错误码映射为用户可见的错误提示。
var ValidationErrorMessages = map[int]string{
	ErrorCodeValidationFailed:  "消息校验失败",
	ErrorCodeNotFriend:         "对方不是您的好友",
	ErrorCodeBlockedByReceiver: "您已被对方拉黑",
	ErrorCodeFriendDeleted:     "好友关系已删除",
	ErrorCodeNotGroupMember:    "您不是该群成员",
	ErrorCodeSenderDisabled:    "发送者账号异常",
	ErrorCodeReceiverDisabled:  "接收者账号异常",
	ErrorCodeServiceUnavail:    "服务暂时不可用，请稍后重试",
}
