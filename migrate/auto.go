package migrate

import (
	"school/models"

	"gorm.io/gorm"
)

// InitAutoMigrate 迁移表
func InitAutoMigrate(db *gorm.DB) {
	panicE(db.AutoMigrate(&models.User{}))
}

func panicE(err error) {
	if err != nil {
		panic(err)
	}
}
