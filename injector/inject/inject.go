//go:build wireinject
// +build wireinject

package inject

import (
	"github.com/google/wire"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/database"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/nsqd"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/repository"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/service"
)

func InitializeApplicationService() (service.ApplicationService, error) {
	wire.Build(
		service.NewApplicationService,
		repository.NewApplicationRepository,
		database.GetDB,
	)

	return nil, nil
}

func InitializeSchedulerService() (service.SchedulerService, error) {
	wire.Build(
		service.NewSchedulerService,
		service.NewApplicationService,
		repository.NewSchedulerRepository,
		repository.NewApplicationRepository,
		database.GetDB,
	)

	return nil, nil
}

func InitializeNsqdProducer() (nsqd.NsqdProducer, error) {
	wire.Build(
		nsqd.NewNsqdProducer,
	)

	return nil, nil
}
