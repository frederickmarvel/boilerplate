package service

import (
	"context"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
)

type SchedulerService interface {
	CreateSchedulerForApplication(ctx context.Context, params CreateSchedulerForApplicationParams) (*entity.Scheduler, error)
	GetSchedulerByCode(ctx context.Context, params GetSchedulerByCodeParams) (*entity.Scheduler, error)
	UpdateSchedulerStatus(ctx context.Context, params UpdateSchedulerStatusParams) error
	DeleteScheduler(ctx context.Context, params DeleteSchedulerParams) error
	GetApplicationSchedulers(ctx context.Context, params GetApplicationSchedulersParams) ([]*entity.Scheduler, error)
}
