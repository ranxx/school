package dao

import (
	"context"
	"school/pkg/db"
)

type Queryer[T any] interface {
	Q(ctx context.Context, q *db.Query) (items []*T, err error)

	Query(ctx context.Context, selector []string, order string, where interface{}, args ...interface{}) (items []*T, err error)

	Create(ctx context.Context, item *T) error

	DeleteByID(ctx context.Context, id int64) error

	GetByID(ctx context.Context, id int64) (*T, error)

	List(ctx context.Context, filter map[string]interface{}, selector []string, offset, limit int64) (total int64, items []*T, err error)

	Updates(ctx context.Context, id int64, updates map[string]interface{}) error
}
