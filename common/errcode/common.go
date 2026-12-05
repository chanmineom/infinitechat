package errcode

// 通用错误码
var (
	ParamsError    = newErrorCode(40000, "请求参数错误")
	NotLoginError  = newErrorCode(40100, "未登录")
	NotAuthError   = newErrorCode(40101, "无权限")
	TokenMissing   = newErrorCode(40102, "令牌缺失")
	TokenExpired   = newErrorCode(40103, "令牌已过期")
	TokenInvalid   = newErrorCode(40104, "令牌无效")
	TokenMismatch  = newErrorCode(40105, "令牌与用户不匹配")
	ForbiddenError = newErrorCode(40300, "禁止访问")
	NotFoundError  = newErrorCode(40400, "请求数据不存在")
)

// 系统错误码
var (
	SystemError           = newErrorCode(50000, "系统内部异常")
	OperationError        = newErrorCode(50001, "操作失败")
	InvalidParameterError = newErrorCode(50003, "参数校验失败")
	PleaseLogin           = newErrorCode(50004, "请先登录")
	SameLoginConflict     = newErrorCode(50005, "账号已在其他地方登录")
	SystemBusy            = newErrorCode(50008, "系统繁忙，请稍后重试")
)
