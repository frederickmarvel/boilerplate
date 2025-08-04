package service

import (
	"fmt"
	"strings"
)

var _ Params = &CreateApplicationParams{}
var _ Params = &RegenerateKeyApplicationParams{}
var _ Params = &ViewApplicationParams{}
var _ Params = &SuspendApplicationParams{}
var _ Params = &UnsuspendApplicationParams{}
var _ Params = &AllowApplicationHostParams{}
var _ Params = &DisallowApplicationHostParams{}

type CreateApplicationParams struct {
	Name       string `json:"name" validate:"required"`
	TotpFactor int    `json:"totp_factor"`
}

func (p *CreateApplicationParams) IsMandatoryFilled() bool {
	return strings.TrimSpace(p.Name) != ""
}

func (p *CreateApplicationParams) MandatorySchema() string {
	return "name"
}

func (p *CreateApplicationParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if strings.TrimSpace(p.Name) == "" {
		errs = append(errs, ParamError{Field: "name", Message: fmt.Sprintf(MandatoryMessage, "name")})
	}

	return
}

type RegenerateKeyApplicationParams struct {
	ID uint `json:"id"`
}

func (p *RegenerateKeyApplicationParams) IsMandatoryFilled() bool {
	return p.ID != 0
}

func (p *RegenerateKeyApplicationParams) MandatorySchema() string {
	return "id"
}

func (p *RegenerateKeyApplicationParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}

	return
}

type ViewApplicationParams struct {
	ID     uint `json:"id"`
	Expose bool `json:"expose"`
}

func (p *ViewApplicationParams) IsMandatoryFilled() bool {
	return p.ID != 0
}

func (p *ViewApplicationParams) MandatorySchema() string {
	return "id"
}

func (p *ViewApplicationParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}

	return
}

type SuspendApplicationParams struct {
	ID uint `json:"id"`
}

func (p *SuspendApplicationParams) IsMandatoryFilled() bool {
	return p.ID != 0
}

func (p *SuspendApplicationParams) MandatorySchema() string {
	return "id"
}

func (p *SuspendApplicationParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}

	return
}

type UnsuspendApplicationParams struct {
	ID uint `json:"id"`
}

func (p *UnsuspendApplicationParams) IsMandatoryFilled() bool {
	return p.ID != 0
}

func (p *UnsuspendApplicationParams) MandatorySchema() string {
	return "id"
}

func (p *UnsuspendApplicationParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}

	return
}

type AllowApplicationHostParams struct {
	ID   uint   `json:"id"`
	Host string `json:"host"`
}

func (p *AllowApplicationHostParams) IsMandatoryFilled() bool {
	return p.ID != 0 && strings.TrimSpace(p.Host) != ""
}

func (p *AllowApplicationHostParams) MandatorySchema() string {
	return "id & host"
}

func (p *AllowApplicationHostParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}
	if strings.TrimSpace(p.Host) == "" {
		errs = append(errs, ParamError{Field: "host", Message: fmt.Sprintf(MandatoryMessage, "host")})
	}

	return
}

type DisallowApplicationHostParams struct {
	ID   uint   `json:"id"`
	Host string `json:"host"`
}

func (p *DisallowApplicationHostParams) IsMandatoryFilled() bool {
	return p.ID != 0 && strings.TrimSpace(p.Host) != ""
}

func (p *DisallowApplicationHostParams) MandatorySchema() string {
	return "id & host"
}

func (p *DisallowApplicationHostParams) MandatoryErrors() (errs []ParamError) {
	errs = make([]ParamError, 0)
	if p.ID == 0 {
		errs = append(errs, ParamError{Field: "id", Message: fmt.Sprintf(MandatoryMessage, "id")})
	}
	if strings.TrimSpace(p.Host) == "" {
		errs = append(errs, ParamError{Field: "host", Message: fmt.Sprintf(MandatoryMessage, "host")})
	}

	return
}
