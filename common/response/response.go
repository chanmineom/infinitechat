package response

import "github.com/chanmineom/infinitechat/common/errcode"

type BaseResponse[T any] struct {
	Code    int    `json:"code"`
	Data    T      `json:"data"`
	Message string `json:"message"`
}

func NewBaseResponse[T any](code int, data T, message string) *BaseResponse[T] {
	return &BaseResponse[T]{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

func Success[T any](data T) *BaseResponse[T] {
	return NewBaseResponse(200, data, "ok")
}

func Fail(err errcode.ErrorCode) *BaseResponse[any] {
	return NewBaseResponse[any](err.Code, nil, err.Message)
}

func FailMsg(err errcode.ErrorCode, message string) *BaseResponse[any] {
	if message == "" {
		return Fail(err)
	}
	return NewBaseResponse[any](err.Code, nil, message)
}

func FailCode(code int, message string) *BaseResponse[any] {
	return NewBaseResponse[any](code, nil, message)
}
