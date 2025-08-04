package v1

import (
	"github.com/gorilla/mux"
)

func Initialize(r *mux.Router) {
	sr := r.PathPrefix("/v1").Subrouter()

	Auth(sr)

	authorizedR := r.PathPrefix("/v1").Subrouter()
	// TODO: Add authentication middleware here
	// authorizedR.Use(middleware.RestApplicationAuthMiddleware)

	// Add the new application and scheduler routes
	Application(authorizedR)
	Scheduler(authorizedR)

	// Existing routes
	Instruction(authorizedR)
	TransactionRaw(authorizedR)
	Inquiry(authorizedR)
}
