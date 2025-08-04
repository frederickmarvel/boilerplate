package v1

import (
	"github.com/gorilla/mux"
)

func Auth(r *mux.Router) {
	v1r := r.PathPrefix("/auth").Subrouter()
	// TODO: Add authentication routes here
	// v1r.Use(middleware.RestApplicationAuthMiddleware)
	_ = v1r // Prevent unused variable error
}
