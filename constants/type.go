package constants

// UserType type
type UserType int

// UserType type
const (
	UserTypeDefault UserType = 0 // 用户
	UserTypeSuper   UserType = 2 // 超级管理员
	UserTypeAdmin   UserType = 4 // 管理员
)
