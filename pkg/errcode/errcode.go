package errcode

// 对齐天机学堂 Java 端约定：成功 code=200，失败 code=0（非 HTTP 语义）
type Code int

const (
	Success Code = 200
	Failed  Code = 0
)

// 业务异常类型
type BizError struct {
	Code Code
	Msg  string
}

func (e *BizError) Error() string { return e.Msg }

func New(msg string) *BizError { return &BizError{Code: Failed, Msg: msg} }

func NewWithCode(code Code, msg string) *BizError { return &BizError{Code: code, Msg: msg} }

// 预定义错误（对齐 ErrorInfo.Msg）
var (
	ErrInvalidVerifyCode = New("验证码错误")
	ErrServerInternal    = New("服务器内部错误")
	ErrDbSave            = New("数据新增失败")
	ErrDbDelete          = New("数据删除失败")
	ErrDbUpdate          = New("数据更新失败")
	ErrOperateFailed     = New("操作失败")
	ErrParamIllegal      = New("请求参数不合法")
	ErrOperateFrequently = New("操作频繁,请稍后重试")
	ErrRequestTimeout    = New("请求超时")
	ErrUserNotExists     = New("用户信息不存在")
	ErrInvalidUserType   = New("无效的用户类型")

	// 用户模块（对齐 UserErrorInfo.Msg）
	ErrInvalidUnOrPw      = New("用户登录信息错误")
	ErrInvalidUn          = New("用户名或手机号不能为空")
	ErrPhoneNotExists     = New("手机号不存在")
	ErrUserIdNotExists    = New("用户id不存在")
	ErrUserFrozen         = New("账号已冻结")
	ErrPhoneAlreadyExists = New("手机号已存在")
	ErrInvalidUserStatus  = New("用户状态不正确")

	// 鉴权模块（对齐 AuthErrorInfo）
	ErrUnauthorized        = NewWithCode(40100, "未登录")
	ErrForbidden           = NewWithCode(40300, "无访问权限")
	ErrExpiredToken        = NewWithCode(40101, "token已过期")
	ErrInvalidToken        = NewWithCode(40102, "无效的token")
	ErrInvalidTokenPayload = NewWithCode(40102, "token参数格式错误")
)
