package models

import (
	"school/pkg/db"
)

// APITbName tab name
var APITbName = (&API{}).TableName()

// API 设置
type API struct {
	db.Base

	Creator   int64  `gorm:"column:creator;size:64;default:0;comment:创建者"`
	AccessKey string `gorm:"column:access_key;type:varchar(128);comment:access key"`
	SecretKey string `gorm:"column:secret_key;type:varchar(128);comment:secret key"`
	UPID      int64  `gorm:"column:upid;size:64;comment:父id"`
}

// TableName ...
func (*API) TableName() string {
	return prefix + "api"
}
