package repository

import (
	"context"
	"errors"

	"gorm.io/gorm/clause"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
	"gorm.io/gorm"
)

type ApplicationRepositoryImpl struct {
	db         *gorm.DB
	tx         *gorm.DB
	whereQuery *gorm.DB
}

func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &ApplicationRepositoryImpl{db: db}
}

func (r ApplicationRepositoryImpl) buildQuery() *gorm.DB {
	if r.whereQuery != nil {
		return r.whereQuery
	}
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

func (r ApplicationRepositoryImpl) Limit(limit int) ApplicationRepository {
	r.whereQuery = r.buildQuery().Limit(limit)
	return r
}

func (r ApplicationRepositoryImpl) Offset(offset int) ApplicationRepository {
	r.whereQuery = r.buildQuery().Offset(offset)
	return r
}

// Page implements ApplicationRepository.
func (r ApplicationRepositoryImpl) Page(page int, perPage int) ApplicationRepository {
	offset := 0
	if page > 1 {
		offset = (page - 1) * perPage
	}
	r.whereQuery = r.buildQuery().Limit(perPage).Offset(offset)
	return r
}

// Order implements ApplicationRepository.
func (r ApplicationRepositoryImpl) Order(order Order, orders ...Order) ApplicationRepository {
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

// StartTx implements ApplicationRepository.
func (r ApplicationRepositoryImpl) StartTx(ctx context.Context, tx ...*gorm.DB) ApplicationRepository {
	if len(tx) > 0 {
		r.tx = tx[0]
	} else {
		r.tx = r.db.WithContext(ctx).Begin()
	}
	return r
}

// RollbackTx implements ApplicationRepository.
func (r ApplicationRepositoryImpl) RollbackTx() error {
	return r.buildQuery().Rollback().Error
}

// CommitTx implements ApplicationRepository.
func (r ApplicationRepositoryImpl) CommitTx() error {
	return r.buildQuery().Commit().Error
}

// GetTx implements ApplicationRepository.
func (r ApplicationRepositoryImpl) GetTx() *gorm.DB {
	return r.buildQuery()
}

// WithTx implements ApplicationRepository.
func (r ApplicationRepositoryImpl) WithTx(tx *gorm.DB) ApplicationRepository {
	r.tx = tx
	return r
}

func (r ApplicationRepositoryImpl) ForID(id uint) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("id = ?", id)
	return r
}

func (r ApplicationRepositoryImpl) ForIDs(ids ...uint) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("id IN (?)", ids)
	return r
}

func (r ApplicationRepositoryImpl) ForCode(code string) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("code = ?", code)
	return r
}

func (r ApplicationRepositoryImpl) ForCodes(codes ...string) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("code IN (?)", codes)
	return r
}

func (r ApplicationRepositoryImpl) ForName(name string) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("name = ?", name)
	return r
}

func (r ApplicationRepositoryImpl) ForNames(names ...string) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("name IN (?)", names)
	return r
}

func (r ApplicationRepositoryImpl) ForActive() ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("is_active = ?", 1)
	return r
}

func (r ApplicationRepositoryImpl) ForInactive() ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("is_active = ?", 0)
	return r
}

func (r ApplicationRepositoryImpl) ForSuspended() ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("is_suspended = ?", 1)
	return r
}

func (r ApplicationRepositoryImpl) ForNotSuspended() ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("is_suspended = ?", 0)
	return r
}

func (r ApplicationRepositoryImpl) ForIPs(ips ...string) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("ip = ? OR ip IN (?)", "*", ips)
	return r
}

func (r ApplicationRepositoryImpl) Get(ctx context.Context) (*entity.Application, error) {
	defer r.Clean() // clean where query on executed
	if r.whereQuery == nil {
		return nil, errors.New("filter query is required")
	}

	db := r.buildQuery().WithContext(ctx)

	var application entity.Application
	err := db.First(&application).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &application, nil
}

func (r ApplicationRepositoryImpl) GetAll(ctx context.Context) ([]*entity.Application, error) {
	defer r.Clean() // clean where query on executed
	db := r.buildQuery().WithContext(ctx)

	var applications []*entity.Application
	if err := db.Find(&applications).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return applications, nil
		}
		return nil, err
	}
	return applications, nil
}

func (r ApplicationRepositoryImpl) Create(ctx context.Context, application *entity.Application) error {
	defer r.Clean() // clean where query on executed
	if application == nil {
		return errors.New("application is required")
	}
	return r.buildQuery().WithContext(ctx).Create(application).Error
}

func (r ApplicationRepositoryImpl) Update(ctx context.Context, application *entity.Application) error {
	defer r.Clean() // clean where query on executed
	if application == nil {
		return errors.New("application is required")
	}

	db := r.buildQuery().WithContext(ctx)

	if db.First(&application, application.ID).RowsAffected == 0 {
		return errors.New("application not found")
	}

	return db.WithContext(ctx).Save(application).Error
}

func (r ApplicationRepositoryImpl) Delete(ctx context.Context, application *entity.Application) error {
	defer r.Clean() // clean where query on executed
	if application == nil {
		return errors.New("application is required")
	}

	db := r.buildQuery().WithContext(ctx)

	if db.First(&application, application.ID).RowsAffected == 0 {
		return errors.New("application not found")
	}

	return db.WithContext(ctx).Delete(application).Error
}

func (r ApplicationRepositoryImpl) Activate(ctx context.Context) error {
	defer r.Clean()
	if r.whereQuery == nil {
		return errors.New("filter query is required")
	}

	db := r.buildQuery().WithContext(ctx)

	var data *entity.Application

	if db.First(&data).RowsAffected == 0 {
		return errors.New("application not found")
	}

	data.IsActive = 1

	return db.Save(data).Error
}

func (r ApplicationRepositoryImpl) Deactivate(ctx context.Context) error {
	defer r.Clean()
	if r.whereQuery == nil {
		return errors.New("filter query is required")
	}

	db := r.buildQuery().WithContext(ctx)

	var data *entity.Application

	if db.First(&data).RowsAffected == 0 {
		return errors.New("application not found")
	}

	data.IsActive = 0

	return db.Save(data).Error
}

func (r ApplicationRepositoryImpl) Suspend(ctx context.Context) error {
	defer r.Clean()
	if r.whereQuery == nil {
		return errors.New("filter query is required")
	}

	db := r.buildQuery().WithContext(ctx)

	var data *entity.Application

	if db.First(&data).RowsAffected == 0 {
		return errors.New("application not found")
	}

	data.IsSuspended = 1

	return db.Save(data).Error
}

func (r ApplicationRepositoryImpl) Unsuspend(ctx context.Context) error {
	defer r.Clean()
	if r.whereQuery == nil {
		return errors.New("filter query is required")
	}

	db := r.buildQuery().WithContext(ctx)

	var data *entity.Application

	if db.First(&data).RowsAffected == 0 {
		return errors.New("application not found")
	}

	data.IsSuspended = 0

	return db.Save(data).Error
}

func (r ApplicationRepositoryImpl) ForApplicationID(applicationID uint) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("application_id = ?", applicationID)
	return r
}

func (r ApplicationRepositoryImpl) GetHosts(ctx context.Context) ([]*entity.ApplicationHost, error) {
	defer r.Clean() // clean where query on executed

	db := r.buildQuery().WithContext(ctx)

	var hosts []*entity.ApplicationHost
	err := db.Find(&hosts).Error
	if err != nil {
		return nil, err
	}

	return hosts, nil
}

func (r ApplicationRepositoryImpl) UpsertHost(ctx context.Context, host *entity.ApplicationHost) error {
	defer r.Clean() // clean where query on executed
	return r.buildQuery().WithContext(ctx).Save(host).Error
}

func (r ApplicationRepositoryImpl) RemoveHost(ctx context.Context, host *entity.ApplicationHost) error {
	defer r.Clean() // clean where query on executed
	return r.buildQuery().WithContext(ctx).Delete(host).Error
}

func (r ApplicationRepositoryImpl) ForApplicationKeyID(applicationKeyID uint) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("application_key_id = ?", applicationKeyID)
	return r
}

func (r ApplicationRepositoryImpl) GetKey(ctx context.Context) (*entity.ApplicationKey, error) {
	defer r.Clean() // clean where query on executed
	if r.whereQuery == nil {
		return nil, errors.New("filter query is required")
	}

	db := r.buildQuery().WithContext(ctx)

	var key entity.ApplicationKey
	err := db.First(&key).Error
	if err != nil {
		return nil, err
	}

	return &key, nil
}

func (r ApplicationRepositoryImpl) GetKeys(ctx context.Context) ([]*entity.ApplicationKey, error) {
	defer r.Clean() // clean where query on executed

	db := r.buildQuery().WithContext(ctx)

	var keys []*entity.ApplicationKey
	err := db.Find(&keys).Error
	if err != nil {
		return nil, err
	}

	return keys, nil
}

func (r ApplicationRepositoryImpl) GenerateKey(ctx context.Context, applicationKey *entity.ApplicationKey) error {
	defer r.Clean() // clean where query on executed
	return r.buildQuery().WithContext(ctx).Create(applicationKey).Error
}

func (r ApplicationRepositoryImpl) DeleteKey(ctx context.Context, applicationKey *entity.ApplicationKey) error {
	defer r.Clean() // clean where query on executed
	return r.buildQuery().WithContext(ctx).Delete(applicationKey).Error
}

func (r ApplicationRepositoryImpl) ActivateKey(ctx context.Context, applicationKey *entity.ApplicationKey) error {
	defer r.Clean() // clean where query on executed
	if applicationKey == nil {
		return errors.New("application key is required")
	}
	db := r.buildQuery().WithContext(ctx)
	if db.First(&applicationKey, applicationKey.ID).RowsAffected == 0 {
		return errors.New("application key not found")
	}

	applicationKey.IsActive = 1

	return db.Save(applicationKey).Error
}

func (r ApplicationRepositoryImpl) DeactivateKey(ctx context.Context, applicationKey *entity.ApplicationKey) error {
	defer r.Clean() // clean where query on executed
	if applicationKey == nil {
		return errors.New("application key is required")
	}
	db := r.buildQuery().WithContext(ctx)
	if db.First(&applicationKey, applicationKey.ID).RowsAffected == 0 {
		return errors.New("application key not found")
	}

	applicationKey.IsActive = 0

	return db.Save(applicationKey).Error
}

func (r ApplicationRepositoryImpl) ForApplicationKeyHostID(applicationKeyHostID uint) ApplicationRepository {
	r.whereQuery = r.buildQuery().Where("application_key_host_id = ?", applicationKeyHostID)
	return r
}

func (r ApplicationRepositoryImpl) GetKeyHost(ctx context.Context) (*entity.ApplicationKeyHost, error) {
	defer r.Clean() // clean where query on executed
	if r.whereQuery == nil {
		return nil, errors.New("filter query is required")
	}

	db := r.buildQuery().WithContext(ctx)

	var keyHost entity.ApplicationKeyHost
	err := db.First(&keyHost).Error
	if err != nil {
		return nil, err
	}

	return &keyHost, nil
}

func (r ApplicationRepositoryImpl) GetKeyHosts(ctx context.Context) ([]*entity.ApplicationKeyHost, error) {
	defer r.Clean() // clean where query on executed

	db := r.buildQuery().WithContext(ctx)

	var keyHosts []*entity.ApplicationKeyHost
	err := db.Find(&keyHosts).Error
	if err != nil {
		return nil, err
	}

	return keyHosts, nil
}

func (r ApplicationRepositoryImpl) UpsertKeyHost(ctx context.Context, keyHost *entity.ApplicationKeyHost) error {
	defer r.Clean() // clean where query on executed
	return r.buildQuery().WithContext(ctx).Save(keyHost).Error
}

func (r ApplicationRepositoryImpl) RemoveKeyHost(ctx context.Context, keyHost *entity.ApplicationKeyHost) error {
	defer r.Clean() // clean where query on executed
	return r.buildQuery().WithContext(ctx).Delete(keyHost).Error
}

func (r ApplicationRepositoryImpl) Clean() ApplicationRepository {
	r.whereQuery = nil
	return r
}
