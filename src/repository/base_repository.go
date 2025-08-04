package repository

import (
	"context"
	"gorm.io/gorm"
)

type OrderOption int

const (
	OrderAsc OrderOption = iota
	OrderDesc
)

type Order struct {
	Column string
	Option OrderOption
}

type BaseRepository[T any] interface {
	buildQuery() *gorm.DB
	Clean() T
	Limit(limit int) T
	Offset(offset int) T
	Page(page int, perPage int) T
	Order(order Order, orders ...Order) T
}

type DBTransaction[T any] interface {
	StartTx(ctx context.Context, tx ...*gorm.DB) T
	RollbackTx() error
	CommitTx() error
	GetTx() *gorm.DB
	WithTx(tx *gorm.DB) T
}

type SignableRepository[T any] interface {
	Resigning(ctx context.Context, id T) error
	ResigningInc(ctx context.Context, ids []T) error
	ResigningExc(ctx context.Context, ids []T) error
	ResigningAll(ctx context.Context) error
}
