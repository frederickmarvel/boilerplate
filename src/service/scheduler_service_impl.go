package service

import (
	"context"
	"fmt"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/repository"
)

var _ SchedulerService = &SchedulerServiceImpl{}

type SchedulerServiceImpl struct {
	repo               repository.SchedulerRepository
	applicationService ApplicationService // This demonstrates service calling another service
}

func NewSchedulerService(
	repo repository.SchedulerRepository,
	applicationService ApplicationService,
) SchedulerService {
	return &SchedulerServiceImpl{
		repo:               repo,
		applicationService: applicationService,
	}
}

func (s *SchedulerServiceImpl) CreateSchedulerForApplication(c context.Context, params CreateSchedulerForApplicationParams) (*entity.Scheduler, error) {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered in CreateSchedulerForApplication: %v\n", r)
		}
	}()

	// Example of calling another service: verify application exists and is active
	// This demonstrates how services can interact with each other
	viewParams := ViewApplicationParams{
		ID:     params.ApplicationID,
		Expose: false,
	}

	err := s.applicationService.ViewApplication(ctx, viewParams)
	if err != nil {
		return nil, fmt.Errorf("application validation failed: %w", err)
	}

	// Create the scheduler
	scheduler := &entity.Scheduler{
		Code:        params.Code,
		Tag:         params.Tag,
		Name:        params.Code, // Using code as name, you can modify this
		Cron:        params.Schedule,
		CronBackup:  params.Schedule,
		Description: params.Description,
		Activable: entity.Activable{
			IsActive: 1,
		},
	}

	err = s.repo.Create(ctx, scheduler)
	if err != nil {
		return nil, fmt.Errorf("failed to create scheduler: %w", err)
	}

	return scheduler, nil
}

func (s *SchedulerServiceImpl) GetSchedulerByCode(c context.Context, params GetSchedulerByCodeParams) (*entity.Scheduler, error) {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered in GetSchedulerByCode: %v\n", r)
		}
	}()

	scheduler, err := s.repo.ForCode(params.Code).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get scheduler by code: %w", err)
	}

	return scheduler, nil
}

func (s *SchedulerServiceImpl) UpdateSchedulerStatus(c context.Context, params UpdateSchedulerStatusParams) error {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered in UpdateSchedulerStatus: %v\n", r)
		}
	}()

	scheduler, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return fmt.Errorf("failed to get scheduler: %w", err)
	}

	if params.IsActive {
		err = s.repo.Activate(ctx, scheduler)
	} else {
		err = s.repo.Deactivate(ctx, scheduler)
	}

	if err != nil {
		return fmt.Errorf("failed to update scheduler status: %w", err)
	}

	return nil
}

func (s *SchedulerServiceImpl) DeleteScheduler(c context.Context, params DeleteSchedulerParams) error {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered in DeleteScheduler: %v\n", r)
		}
	}()

	scheduler, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return fmt.Errorf("failed to get scheduler: %w", err)
	}

	err = s.repo.Delete(ctx, scheduler)
	if err != nil {
		return fmt.Errorf("failed to delete scheduler: %w", err)
	}

	return nil
}

func (s *SchedulerServiceImpl) GetApplicationSchedulers(c context.Context, params GetApplicationSchedulersParams) ([]*entity.Scheduler, error) {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered in GetApplicationSchedulers: %v\n", r)
		}
	}()

	// Example of calling another service: verify application exists
	viewParams := ViewApplicationParams{
		ID:     params.ApplicationID,
		Expose: false,
	}

	err := s.applicationService.ViewApplication(ctx, viewParams)
	if err != nil {
		return nil, fmt.Errorf("application validation failed: %w", err)
	}

	// Get all schedulers (in a real implementation, you might filter by application_id)
	schedulers, err := s.repo.ForActive().GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get application schedulers: %w", err)
	}

	return schedulers, nil
}
