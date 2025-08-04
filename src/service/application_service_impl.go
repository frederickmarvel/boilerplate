package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"git.verzth.work/go/utils"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/helpers"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/types"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/repository"
)

var _ ApplicationService = &ApplicationServiceImpl{}

type ApplicationServiceImpl struct {
	repo repository.ApplicationRepository
}

func NewApplicationService(repo repository.ApplicationRepository) ApplicationService {
	return &ApplicationServiceImpl{
		repo: repo,
	}
}

func (s ApplicationServiceImpl) CreateApplication(c context.Context, params CreateApplicationParams) (*entity.Application, error) {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s - Recovered in CreateApplication: %v\n", helpers.GetCaller(), r)
		}
	}()

	app := &entity.Application{
		ServerKey:  types.EncryptedAES(utils.RandString(32)),
		ClientKey:  types.EncryptedAES(utils.RandString(32)),
		Name:       params.Name,
		TotpFactor: params.TotpFactor,
		Activable: entity.Activable{
			IsActive: 1,
		},
	}

	err := s.repo.Create(ctx, app)
	if err != nil {
		return nil, err
	}

	return app, nil
}

func (s ApplicationServiceImpl) RegenerateKeyApplication(c context.Context, params RegenerateKeyApplicationParams) (*entity.Application, error) {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s - Recovered in RegenerateApplication: %v\n", helpers.GetCaller(), r)
		}
	}()

	app, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return nil, err
	}

	app.ServerKey = types.EncryptedAES(utils.RandString(32))
	app.ClientKey = types.EncryptedAES(utils.RandString(32))

	err = s.repo.Update(ctx, app)
	if err != nil {
		return nil, err
	}

	return app, nil
}

func (s ApplicationServiceImpl) ViewApplication(c context.Context, params ViewApplicationParams) error {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s - Recovered in ViewApplication: %v\n", helpers.GetCaller(), r)
		}
	}()

	app, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return err
	}

	if !params.Expose {
		app.ServerKey = ""
		app.ClientKey = ""
	}

	jsonStr, _ := json.MarshalIndent(app, "", "  ")
	fmt.Printf("Application ID: %d\n %s\n", app.ID, string(jsonStr))

	return nil
}

func (s ApplicationServiceImpl) SuspendApplication(c context.Context, params SuspendApplicationParams) error {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s - Recovered in SuspendApplication: %v\n", helpers.GetCaller(), r)
		}
	}()

	app, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return err
	}

	if app == nil {
		return fmt.Errorf("application not found")
	}

	err = s.repo.ForID(app.ID).Suspend(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s ApplicationServiceImpl) UnsuspendApplication(c context.Context, params UnsuspendApplicationParams) error {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s - Recovered in UnsuspendApplication: %v\n", helpers.GetCaller(), r)
		}
	}()

	app, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return err
	}

	if app == nil {
		return fmt.Errorf("application not found")
	}

	err = s.repo.ForID(app.ID).Unsuspend(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s ApplicationServiceImpl) AllowApplicationHost(c context.Context, params AllowApplicationHostParams) error {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s - Recovered in AllowApplicationHost: %v\n", helpers.GetCaller(), r)
		}
	}()

	app, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return err
	}

	if app == nil {
		return fmt.Errorf("application not found")
	}

	app.HostIps = append(app.HostIps, params.Host)
	utils.Slice.Uniquify(&app.HostIps)

	err = s.repo.Update(ctx, app)
	if err != nil {
		return err
	}

	return nil
}

func (s ApplicationServiceImpl) DisallowApplicationHost(c context.Context, params DisallowApplicationHostParams) error {
	ctx, done := context.WithCancel(c)
	defer done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s - Recovered in DisallowApplicationHost: %v\n", helpers.GetCaller(), r)
		}
	}()

	app, err := s.repo.ForID(params.ID).Get(ctx)
	if err != nil {
		return err
	}

	if app == nil {
		return fmt.Errorf("application not found")
	}

	utils.Slice.RemoveWhere(&app.HostIps, func(i int) bool {
		return strings.EqualFold(app.HostIps[i], params.Host)
	})

	err = s.repo.Update(ctx, app)
	if err != nil {
		return err
	}

	return nil
}
