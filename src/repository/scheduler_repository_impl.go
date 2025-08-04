package repository

import (
	"context"
	"errors"
	"fmt"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SchedulerRepositoryImpl struct {
	db         *gorm.DB
	tx         *gorm.DB
	whereQuery *gorm.DB
}

func NewSchedulerRepository(
	db *gorm.DB,
) SchedulerRepository {
	return &SchedulerRepositoryImpl{
		db: db,
	}
}

func (r SchedulerRepositoryImpl) buildQuery() *gorm.DB {
	if r.whereQuery != nil {
		return r.whereQuery
	}
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

func (r SchedulerRepositoryImpl) Limit(limit int) SchedulerRepository {
	r.whereQuery = r.buildQuery().Limit(limit)
	return r
}

func (r SchedulerRepositoryImpl) Offset(offset int) SchedulerRepository {
	r.whereQuery = r.buildQuery().Offset(offset)
	return r
}

// Page implements SchedulerRepository.
func (r SchedulerRepositoryImpl) Page(page int, perPage int) SchedulerRepository {
	offset := 0
	if page > 1 {
		offset = (page - 1) * perPage
	}
	r.whereQuery = r.buildQuery().Limit(perPage).Offset(offset)
	return r
}

// Order implements SchedulerRepository.
func (r SchedulerRepositoryImpl) Order(order Order, orders ...Order) SchedulerRepository {
	r.whereQuery = r.buildQuery().Order(clause.OrderByColumn{
		Column: clause.Column{Name: order.Column},
		Desc:   order.Option == OrderDesc,
	})
	for _, ord := range orders {
		r.whereQuery = r.buildQuery().Order(clause.OrderByColumn{
			Column: clause.Column{Name: ord.Column},
			Desc:   ord.Option == OrderDesc,
		})
	}
	return r
}

// StartTx implements SchedulerRepository.
func (r SchedulerRepositoryImpl) StartTx(ctx context.Context, tx ...*gorm.DB) SchedulerRepository {
	if len(tx) > 0 {
		r.tx = tx[0]
	} else {
		r.tx = r.db.WithContext(ctx).Begin()
	}
	return r
}

// RollbackTx implements SchedulerRepository.
func (r SchedulerRepositoryImpl) RollbackTx() error {
	return r.buildQuery().Rollback().Error
}

// CommitTx implements SchedulerRepository.
func (r SchedulerRepositoryImpl) CommitTx() error {
	return r.buildQuery().Commit().Error
}

// GetTx implements SchedulerRepository.
func (r SchedulerRepositoryImpl) GetTx() *gorm.DB {
	return r.buildQuery()
}

// WithTx implements SchedulerRepository.
func (r SchedulerRepositoryImpl) WithTx(tx *gorm.DB) SchedulerRepository {
	r.tx = tx
	return r
}

func (r SchedulerRepositoryImpl) Clean() SchedulerRepository {
	r.whereQuery = nil
	return r
}

func (r SchedulerRepositoryImpl) ForID(id uint) SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("id = ?", id)
	return r
}

func (r SchedulerRepositoryImpl) ForIDs(ids ...uint) SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("id IN (?)", ids)
	return r
}

func (r SchedulerRepositoryImpl) ForCode(code string) SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("code = ?", code)
	return r
}

func (r SchedulerRepositoryImpl) ForCodes(codes ...string) SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("code IN (?)", codes)
	return r
}

func (r SchedulerRepositoryImpl) ForTag(tag string) SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("tag = ?", tag)
	return r
}

func (r SchedulerRepositoryImpl) ForTags(tags ...string) SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("tag IN (?)", tags)
	return r
}

func (r SchedulerRepositoryImpl) ForActive() SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("is_active > 0")
	return r
}

func (r SchedulerRepositoryImpl) ForInactive() SchedulerRepository {
	r.whereQuery = r.buildQuery().Where("is_active = 0")
	return r
}

func (r SchedulerRepositoryImpl) Get(ctx context.Context) (*entity.Scheduler, error) {
	defer r.Clean()
	if r.whereQuery == nil {
		return nil, errors.New("filter query is required")
	}
	var data *entity.Scheduler
	if err := r.buildQuery().First(&data).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return data, nil
}

func (r SchedulerRepositoryImpl) GetAll(ctx context.Context) ([]*entity.Scheduler, error) {
	defer r.Clean()
	var list []*entity.Scheduler
	err := r.buildQuery().Order("created_at").Find(&list).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return list, nil
		}
		return nil, err
	}
	return list, nil
}

func (r SchedulerRepositoryImpl) Create(ctx context.Context, data *entity.Scheduler) error {
	defer r.Clean() // Clean where query on executed
	if data == nil {
		return errors.New("scheduler cannot be nil")
	}

	db := r.db.WithContext(ctx)

	if db.First(&entity.Scheduler{}, "code=?", data.Code).RowsAffected > 0 {
		return fmt.Errorf("scheduler already exist with code %s", data.Code)
	}

	return db.Create(&data).Error
}

func (r SchedulerRepositoryImpl) Update(ctx context.Context, data *entity.Scheduler) error {
	defer r.Clean() // Clean where query on executed
	if data == nil {
		return errors.New("scheduler cannot be nil")
	}

	db := r.db.WithContext(ctx)

	if db.First(&entity.Scheduler{}, "id!=? AND code=?", data.ID, data.Code).RowsAffected > 0 {
		return fmt.Errorf("scheduler already exist with code %s", data.Code)
	}

	return db.Save(&data).Error
}

func (r SchedulerRepositoryImpl) Delete(ctx context.Context, data *entity.Scheduler) error {
	defer r.Clean() // Clean where query on executed
	if data == nil {
		return errors.New("scheduler cannot be nil")
	}

	db := r.db.WithContext(ctx)

	if db.First(&entity.Scheduler{}, "id=?", data.ID).RowsAffected > 0 {
		return fmt.Errorf("scheduler not found with id %d", data.ID)
	}

	return db.Delete(&data).Error
}

func (r SchedulerRepositoryImpl) Activate(ctx context.Context, data *entity.Scheduler) error {
	defer r.Clean() // Clean where query on executed
	db := r.db.WithContext(ctx)

	if db.First(&data, data.ID).RowsAffected == 0 {
		return fmt.Errorf("scheduler not found with id %d", data.ID)
	}

	data.IsActive = 1

	return db.Save(data).Error
}

func (r SchedulerRepositoryImpl) Deactivate(ctx context.Context, data *entity.Scheduler) error {
	defer r.Clean() // Clean where query on executed
	db := r.buildQuery().WithContext(ctx)

	if db.First(&data, data.ID).RowsAffected == 0 {
		return fmt.Errorf("scheduler not found with id %d", data.ID)
	}

	data.IsActive = 0

	return db.Save(data).Error
}
