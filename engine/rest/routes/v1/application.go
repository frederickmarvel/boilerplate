package v1

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/injector/rest"
)

func Application(r *mux.Router) {
	ctrl, err := rest.InitializeApplicationController()
	if err != nil {
		fmt.Printf("Failed to initialize application controller: %v\n", err)
		return
	}

	sr := r.PathPrefix("/application").Subrouter()

	// Application management endpoints
	sr.HandleFunc("", ctrl.CreateApplication).Methods(http.MethodPost)
	sr.HandleFunc("/{id:[0-9]+}", ctrl.ViewApplication).Methods(http.MethodGet)
	sr.HandleFunc("/{id:[0-9]+}/regenerate-key", ctrl.RegenerateKeyApplication).Methods(http.MethodPut)
	sr.HandleFunc("/{id:[0-9]+}/suspend", ctrl.SuspendApplication).Methods(http.MethodPut)
	sr.HandleFunc("/{id:[0-9]+}/unsuspend", ctrl.UnsuspendApplication).Methods(http.MethodPut)
	sr.HandleFunc("/{id:[0-9]+}/allow-host", ctrl.AllowApplicationHost).Methods(http.MethodPost)
	sr.HandleFunc("/{id:[0-9]+}/disallow-host", ctrl.DisallowApplicationHost).Methods(http.MethodDelete)
}
