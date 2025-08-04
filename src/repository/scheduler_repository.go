package repository

import (
	"context"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
)

type SchedulerRepository interface {
	BaseRepository[SchedulerRepository]
	DBTransaction[SchedulerRepository]

	Get(ctx context.Context) (*entity.Scheduler, error)
	GetAll(ctx context.Context) ([]*entity.Scheduler, error)

	ForID(id uint) SchedulerRepository
	ForIDs(ids ...uint) SchedulerRepository
	ForCode(code string) SchedulerRepository
	ForCodes(codes ...string) SchedulerRepository
	ForTag(tag string) SchedulerRepository
	ForTags(tags ...string) SchedulerRepository
	ForActive() SchedulerRepository
	ForInactive() SchedulerRepository

	Create(ctx context.Context, data *entity.Scheduler) error
	Update(ctx context.Context, data *entity.Scheduler) error
	Delete(ctx context.Context, data *entity.Scheduler) error

	Activate(ctx context.Context, data *entity.Scheduler) error
	Deactivate(ctx context.Context, data *entity.Scheduler) error
}
