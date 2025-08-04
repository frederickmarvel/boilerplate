package service

import (
	"context"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/model/entity"
)

type ApplicationService interface {
	CreateApplication(ctx context.Context, params CreateApplicationParams) (*entity.Application, error)
	RegenerateKeyApplication(ctx context.Context, params RegenerateKeyApplicationParams) (*entity.Application, error)
	ViewApplication(ctx context.Context, params ViewApplicationParams) error
	SuspendApplication(ctx context.Context, params SuspendApplicationParams) error
	UnsuspendApplication(ctx context.Context, params UnsuspendApplicationParams) error
	AllowApplicationHost(ctx context.Context, params AllowApplicationHostParams) error
	DisallowApplicationHost(ctx context.Context, params DisallowApplicationHostParams) error
}
