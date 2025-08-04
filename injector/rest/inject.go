//go:build wireinject
// +build wireinject

package rest

import (
	"github.com/google/wire"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/engine/rest/controller"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/database"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/repository"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/service"
)

// InitializeApplicationController initializes the application controller with all dependencies
func InitializeApplicationController() (controller.ApplicationController, error) {
	wire.Build(
		controller.NewApplicationController,
		service.NewApplicationService,
		repository.NewApplicationRepository,
		database.GetDB,
	)

	return nil, nil
}

// InitializeSchedulerController initializes the scheduler controller with all dependencies
func InitializeSchedulerController() (controller.SchedulerController, error) {
	wire.Build(
		controller.NewSchedulerController,
		service.NewSchedulerService,
		service.NewApplicationService, // SchedulerService depends on ApplicationService
		repository.NewSchedulerRepository,
		repository.NewApplicationRepository,
		database.GetDB,
	)

	return nil, nil
}

// InitializeAllControllers initializes all controllers with their dependencies
func InitializeAllControllers() (*controller.Controllers, error) {
	wire.Build(
		controller.NewControllers,
		controller.NewApplicationController,
		controller.NewSchedulerController,
		service.NewApplicationService,
		service.NewSchedulerService,
		repository.NewApplicationRepository,
		repository.NewSchedulerRepository,
		database.GetDB,
	)

	return nil, nil
}
