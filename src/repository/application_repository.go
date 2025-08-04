package repository

import (
	"context"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
)

type ApplicationRepository interface {
	BaseRepository[ApplicationRepository]
	DBTransaction[ApplicationRepository]

	ForID(id uint) ApplicationRepository
	ForIDs(ids ...uint) ApplicationRepository
	ForCode(code string) ApplicationRepository
	ForCodes(codes ...string) ApplicationRepository
	ForName(name string) ApplicationRepository
	ForNames(names ...string) ApplicationRepository
	ForActive() ApplicationRepository
	ForInactive() ApplicationRepository
	ForSuspended() ApplicationRepository
	ForNotSuspended() ApplicationRepository
	ForIPs(ips ...string) ApplicationRepository

	Get(ctx context.Context) (*entity.Application, error)
	GetAll(ctx context.Context) ([]*entity.Application, error)
	Create(ctx context.Context, application *entity.Application) error
	Update(ctx context.Context, application *entity.Application) error
	Delete(ctx context.Context, application *entity.Application) error
	Activate(ctx context.Context) error
	Deactivate(ctx context.Context) error
	Suspend(ctx context.Context) error
	Unsuspend(ctx context.Context) error

	ForApplicationID(applicationID uint) ApplicationRepository
	GetHosts(ctx context.Context) ([]*entity.ApplicationHost, error)
	UpsertHost(ctx context.Context, host *entity.ApplicationHost) error
	RemoveHost(ctx context.Context, host *entity.ApplicationHost) error

	ForApplicationKeyID(applicationKeyID uint) ApplicationRepository
	GetKey(ctx context.Context) (*entity.ApplicationKey, error)
	GetKeys(ctx context.Context) ([]*entity.ApplicationKey, error)
	GenerateKey(ctx context.Context, applicationKey *entity.ApplicationKey) error
	DeleteKey(ctx context.Context, applicationKey *entity.ApplicationKey) error
	ActivateKey(ctx context.Context, applicationKey *entity.ApplicationKey) error
	DeactivateKey(ctx context.Context, applicationKey *entity.ApplicationKey) error

	ForApplicationKeyHostID(applicationKeyHostID uint) ApplicationRepository
	GetKeyHost(ctx context.Context) (*entity.ApplicationKeyHost, error)
	GetKeyHosts(ctx context.Context) ([]*entity.ApplicationKeyHost, error)
	UpsertKeyHost(ctx context.Context, keyHost *entity.ApplicationKeyHost) error
	RemoveKeyHost(ctx context.Context, keyHost *entity.ApplicationKeyHost) error
}
