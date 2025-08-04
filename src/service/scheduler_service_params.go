package service

import (
	"fmt"
	"strings"
)

var _ Params = &CreateSchedulerForApplicationParams{}
var _ Params = &GetSchedulerByCodeParams{}
var _ Params = &UpdateSchedulerStatusParams{}
var _ Params = &DeleteSchedulerParams{}
var _ Params = &GetApplicationSchedulersParams{}

type CreateSchedulerForApplicationParams struct {
	ApplicationID uint   `json:"application_id" validate:"required"`
	Code          string `json:"code" validate:"required"`
	Tag           string `json:"tag"`
	Schedule      string `json:"schedule" validate:"required"`
	Description   string `json:"description"`
}

func (p *CreateSchedulerForApplicationParams) IsMandatoryFilled() bool {
	return p.ApplicationID != 0 && strings.TrimSpace(p.Code) != "" && strings.TrimSpace(p.Schedule) != ""
}

func (p *CreateSchedulerForApplicationParams) MandatorySchema() string {
	return "application_id, code, schedule"
}

func (p *CreateSchedulerForApplicationParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ApplicationID == 0 {
		errs = append(errs, ParamError{Field: "application_id", Message: fmt.Sprintf(MandatoryMessage, "application_id")})
	}
	if strings.TrimSpace(p.Code) == "" {
		errs = append(errs, ParamError{Field: "code", Message: fmt.Sprintf(MandatoryMessage, "code")})
	}
	if strings.TrimSpace(p.Schedule) == "" {
		errs = append(errs, ParamError{Field: "schedule", Message: fmt.Sprintf(MandatoryMessage, "schedule")})
	}
	return
}

type GetSchedulerByCodeParams struct {
	Code string `json:"code" validate:"required"`
}

func (p *GetSchedulerByCodeParams) IsMandatoryFilled() bool {
	return strings.TrimSpace(p.Code) != ""
}

func (p *GetSchedulerByCodeParams) MandatorySchema() string {
	return "code"
}

func (p *GetSchedulerByCodeParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if strings.TrimSpace(p.Code) == "" {
		errs = append(errs, ParamError{Field: "code", Message: fmt.Sprintf(MandatoryMessage, "code")})
	}
	return
}

type UpdateSchedulerStatusParams struct {
	ID       uint `json:"id" validate:"required"`
	IsActive bool `json:"is_active"`
}

func (p *UpdateSchedulerStatusParams) IsMandatoryFilled() bool {
	return p.ID != 0
}

func (p *UpdateSchedulerStatusParams) MandatorySchema() string {
	return "id"
}

func (p *UpdateSchedulerStatusParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}
	return
}

type DeleteSchedulerParams struct {
	ID uint `json:"id" validate:"required"`
}

func (p *DeleteSchedulerParams) IsMandatoryFilled() bool {
	return p.ID != 0
}

func (p *DeleteSchedulerParams) MandatorySchema() string {
	return "id"
}

func (p *DeleteSchedulerParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}
	return
}

type GetApplicationSchedulersParams struct {
	ApplicationID uint `json:"application_id" validate:"required"`
}

func (p *GetApplicationSchedulersParams) IsMandatoryFilled() bool {
	return p.ApplicationID != 0
}

func (p *GetApplicationSchedulersParams) MandatorySchema() string {
	return "application_id"
}

func (p *GetApplicationSchedulersParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ApplicationID == 0 {
		errs = append(errs, ParamError{Field: "application_id", Message: fmt.Sprintf(MandatoryMessage, "application_id")})
	}
	return
}
