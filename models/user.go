package models

import (
	"school/constants"
	"school/pkg/db"
)

// User ...
type User struct {
	db.Base

	Name string             `gorm:"column:name;unique;type:varchar(64);comment:用户名"`
	Pwd  string             `gorm:"column:pwd;type:varchar(128);comment:密码"`
	Type constants.UserType `gorm:"column:type;size:64;default:0;comment:类型"`
}

// TableName ...
func (*User) TableName() string {
	return prefix + "user"
}

// GetID get id
func (u User) GetID() int64 {
	return u.ID
}

// IsAdmin is
func (u *User) IsAdmin() bool {
	return u.Type == constants.UserTypeAdmin || u.Type == constants.UserTypeSuper
}

// IsAdmin2 2
func (u *User) IsAdmin2() bool {
	return u.Type == constants.UserTypeAdmin
}

// IsDefault default
func (u *User) IsDefault() bool {
	return u.Type == constants.UserTypeDefault
}

// IsSuper supper
func (u *User) IsSuper() bool {
	return u.Type == constants.UserTypeSuper
}

// AdminOp op
func (u *User) AdminOp() bool {
	return u.Type == constants.UserTypeDefault
}
