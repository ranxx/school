package errors

// Code err code
type Code int

// Code err code
const (
	ErrInternalServer        Code = 100000 // Internal Server Error
	ErrBadRequest            Code = 100001 // Bad request body or query error
	ErrAuthVerify            Code = 100002 // Auth verify error
	ErrPermissionDenied      Code = 100003 // Permission denied
	ErrNotFound              Code = 100004 // Not found
	ErrUserAlreadyRegistered Code = 100005 // User already registered
	ErrGenerateCaptcha       Code = 100006 // Generate captcha error
	ErrTokenInvalid          Code = 100007 // Invalid token
	ErrUserNotFound          Code = 100008 // User not found
	ErrCaptchaIncorrect      Code = 100009 // Captcha incorrect
	ErrRepeatedRequest       Code = 100010 // Repeated request
)
