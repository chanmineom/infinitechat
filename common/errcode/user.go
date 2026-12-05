package errcode

// 用户相关错误码
var (
	PhoneEmailError    = newErrorCode(70000, "手机号/邮箱格式错误")
	UserAlreadyExists  = newErrorCode(70001, "用户已存在")
	UserNotExists      = newErrorCode(70002, "用户不存在")
	RegisterError      = newErrorCode(70003, "注册失败")
	LoginErrorCode     = newErrorCode(70004, "验证码错误")
	LoginError         = newErrorCode(70005, "登陆失败，用户名或密码错误")
	LoginPasswordError = newErrorCode(70006, "两次输入密码不一致")
)
