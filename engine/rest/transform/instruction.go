package transform

import "gitlab.com/hmcorp/go-sdk/datatype"

type Agent struct {
	ID          uint             `json:"id" transx:"id"`
	Code        string           `json:"code" transx:"code"`
	Name        string           `json:"name" transx:"name"`
	Description string           `json:"description" transx:"description"`
	Attributes  datatype.MapJSON `json:"attributes" transx:"attributes"`
}
