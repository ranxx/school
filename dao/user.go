package dao

import (
	"context"
	"fmt"

	"school/errors"
	"school/models"
	"school/pkg/db"

	"gorm.io/gorm"
)

type User interface {
	Queryer[models.User]

	Get(ctx context.Context, name string) (*models.User, error)

	IsExistName(ctx context.Context, name string) (bool, error)
}

// user user
type user struct {
	db *gorm.DB
}

// NewUser new user
func NewUser(db *gorm.DB) User {
	return &user{
		db: db,
	}
}

// Q q
func (u *user) Q(ctx context.Context, q *db.Query) (items []*models.User, err error) {
	err = q.Q(u.db.Model(&models.User{}).WithContext(ctx), &items)
	return
}

// Query 查询
func (u *user) Query(ctx context.Context, selector []string, order string, where interface{}, args ...interface{}) (items []*models.User, err error) {
	err = db.NewQuery(&db.Query{
		Select: selector,
		Order:  order,
		Where:  where,
		Args:   args,
	}).Q(u.db.Model(&models.User{}).WithContext(ctx), &items)
	return
}

// Create 创建
func (u *user) Create(ctx context.Context, item *models.User) error {
	return u.db.WithContext(ctx).Create(item).Error
}

// DeleteByID id
func (u *user) DeleteByID(ctx context.Context, id int64) error {
	return u.db.Model(&models.User{}).WithContext(ctx).Where("id = ?", id).Delete(&models.User{}).Error
}

// GetByID 获取
func (u *user) GetByID(ctx context.Context, id int64) (*models.User, error) {
	item := models.User{}

	ret := u.db.Model(&models.User{}).WithContext(ctx).Where("id = ?", id).First(&item)
	if ret.RowsAffected == 0 && ret.Error == gorm.ErrRecordNotFound {
		return nil, errors.NewErrCode(errors.ErrUserNotFound, "用户不存在")
	}
	if ret.Error != nil {
		return nil, ret.Error
	}
	return &item, nil
}

// List 列表
func (u *user) List(ctx context.Context, filter map[string]interface{}, selector []string, offset, limit int64) (total int64, items []*models.User, err error) {
	items = make([]*models.User, 0, 10)

	dbr := u.db.Model(&models.User{}).WithContext(ctx)
	for k, v := range filter {
		switch k {
		case "keywords":
			str := "%" + fmt.Sprintf("%v", v) + "%"
			dbr = dbr.Where("name like ?", str)
		case "ids":
			dbr = dbr.Where("id in (?)", v)
		case "and":
			dbr = dbr.Where(v)
		case "or":
			dbr = dbr.Where(v)
		default:
			dbr = dbr.Where(fmt.Sprintf("`%s` = ?", k), v)
		}
	}

	total = int64(0)
	if err = dbr.Count(&total).Error; err != nil {
		return
	}
	if len(selector) > 0 {
		dbr = dbr.Select(selector)
	}
	err = db.Pager(dbr.Order("created_at desc"), offset, limit).Find(&items).Error
	if err != nil {
		return
	}
	return
}

// Update 更新
func (u *user) Updates(ctx context.Context, id int64, updates map[string]interface{}) error {
	dbr := u.db.Model(&models.User{}).WithContext(ctx).Where("id = ?", id).Updates(updates)
	if dbr.Error == nil && dbr.RowsAffected == 0 {
		return errors.NewErrCode(errors.ErrUserNotFound, "用户不存在")
	}
	return dbr.Error
}

// IsExistName name是否存在
func (u *user) IsExistName(ctx context.Context, name string) (bool, error) {
	total := (int64)(0)
	if err := u.db.Model(&models.User{}).WithContext(ctx).Where("name = ?", name).Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

// Get 获取
func (u *user) Get(ctx context.Context, name string) (*models.User, error) {
	item := models.User{}

	ret := u.db.Model(&models.User{}).WithContext(ctx).Where("name = ?", name).First(&item)
	if ret.RowsAffected == 0 && ret.Error == gorm.ErrRecordNotFound {
		return nil, errors.NewErrCode(errors.ErrUserNotFound, "用户不存在")
	}
	if ret.Error != nil {
		return nil, ret.Error
	}
	return &item, nil
}

// DeleteByFilter filter
func (u *user) DeleteByFilter(ctx context.Context, filter map[string]interface{}) error {
	dbr := u.db.Model(&models.User{}).WithContext(ctx)
	for k, v := range filter {
		switch k {
		case "ids":
			dbr = dbr.Where("id in (?)", v)
		case "and":
			dbr = dbr.Where(v)
		case "or":
			dbr = dbr.Or(v)
		default:
			dbr = dbr.Where(fmt.Sprintf("`%s` = ?", k), v)
		}
	}
	return dbr.Delete(&models.User{}).Error
}
