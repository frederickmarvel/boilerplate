package service

const (
	Limit                   = 10
	MaxLimit                = 1000
	UnauthorizedApplication = "Unauthorized Application"
	MandatoryMessage        = "%s is mandatory"
)

type Params interface {
	IsMandatoryFilled() bool
	MandatorySchema() string
	MandatoryErrors() []ParamError
}

type Limited interface {
	GetLimit() int
	GetOffset() int
}

type Paginated interface {
	GetPage() int
	GetPerPage() int
}

type ParamError struct {
	Field   string `json:"field" transx:"field"`
	Message string `json:"message" transx:"message"`
}
