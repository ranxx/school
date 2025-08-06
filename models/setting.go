package models

import (
	"school/pkg/db"
)

// SettingTbName tab name
var SettingTbName = (&Setting{}).TableName()

// Setting 设置
type Setting struct {
	db.Base

	Tax int64 `gorm:"column:tax;size:64;comment:税费"`
}

// TableName ...
func (*Setting) TableName() string {
	return prefix + "setting"
}
