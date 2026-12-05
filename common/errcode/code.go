package errcode

type ErrorCode struct {
	Code    int
	Message string
	Cause   error
}

func New(code int, message string) ErrorCode {
	return newErrorCode(code, message)
}

func (e ErrorCode) WithMessage(msg string) ErrorCode {
	e.Message = msg
	return e
}

func (e ErrorCode) WithCause(cause error) ErrorCode {
	e.Cause = cause
	return e
}

// 实现 error 接口
func (e ErrorCode) Error() string {
	return e.Message
}

// 拿到真实原因
func (e ErrorCode) Unwrap() error {
	return e.Cause
}

func WrapError(code ErrorCode, cause error) ErrorCode {
	return ErrorCode{
		Code:    code.Code,
		Message: code.Message,
		Cause:   cause,
	}
}

func newErrorCode(code int, message string) ErrorCode {
	return ErrorCode{
		Code:    code,
		Message: message,
	}
}
