package errorx

import (
	"errors"
	"fmt"
)

// Error 是业务错误。
type Error struct {
	Code  int
	Msg   string
	Cause error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Msg, e.Cause)
	}
	return e.Msg
}

func (e *Error) Unwrap() error {
	return e.Cause
}

// New 创建一个业务错误。
func New(code int, msg string) *Error {
	return &Error{
		Code: code,
		Msg:  msg,
	}
}

// WithMsg 返回 e 的一个副本，其消息不同。
func WithMsg(e *Error, msg string) *Error {
	return &Error{
		Code: e.Code,
		Msg:  msg,
	}
}

// WithCause 返回 e 的一个副本，携带底层原因。
func WithCause(e *Error, cause error) *Error {
	return &Error{
		Code:  e.Code,
		Msg:   e.Msg,
		Cause: cause,
	}
}

// As 从 err 中提取第一个 *Error。
func As(err error) (*Error, bool) {
	var target *Error
	ok := errors.As(err, &target)
	return target, ok
}

// 应用错误码。
var (
	// 40xxx common
	ErrParams      = New(40000, "请求参数错误")
	ErrNotLogin    = New(40100, "未登录")
	ErrNoAuth      = New(40101, "无权限")
	ErrTokenMiss   = New(40102, "令牌缺失")
	ErrTokenExpire = New(40103, "令牌已过期")
	ErrTokenBad    = New(40104, "令牌无效")
	ErrTokenMatch  = New(40105, "令牌与用户不匹配")
	ErrForbidden   = New(40300, "禁止访问")
	ErrNotFound    = New(40400, "请求数据不存在")

	// 50xxx system
	ErrSystem      = New(50000, "系统内部异常")
	ErrOperation   = New(50001, "操作失败")
	ErrInvalidArg  = New(50003, "参数校验失败")
	ErrPleaseLogin = New(50004, "请先登录")
	ErrLoginDup    = New(50005, "账号已在其他地方登录")
	ErrSystemBusy  = New(50008, "系统繁忙，请稍后重试")

	// 70xxx user
	ErrPhoneEmail       = New(70000, "手机号/邮箱格式错误")
	ErrUserExists       = New(70001, "用户已存在")
	ErrUserNotFound     = New(70002, "用户不存在")
	ErrRegister         = New(70003, "注册失败")
	ErrCaptcha          = New(70004, "验证码错误")
	ErrLogin            = New(70005, "登录失败, 用户名或密码错误")
	ErrPasswordMismatch = New(70006, "两次密码不一致")

	// 90xxx websocket
	ErrSignalType     = New(90000, "单聊消息必须指定接收者")
	ErrGroupType      = New(90001, "群聊消息不需要指定接收者")
	ErrInvalidToken   = New(90003, "无效token，请重新登录")
	ErrUserEmailEmpty = New(90004, "用户邮箱列表为空，请检查用户服务是否正常或没有用户注册")
)
