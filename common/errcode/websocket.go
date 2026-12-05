package errcode

// WebSocket 参数错误码
var (
	SignalTypeError    = newErrorCode(90000, "单聊消息必须指定接收者")
	GroupTypeError     = newErrorCode(90001, "群聊消息不需要指定接收者")
	InvalidToken       = newErrorCode(90003, "无效token，请重新登录")
	UserEmailListEmpty = newErrorCode(90004, "用户邮箱列表为空，请检查用户服务是否正常或没有用户注册")
)
