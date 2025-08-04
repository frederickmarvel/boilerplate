package v1

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/injector/rest"
)

func Scheduler(r *mux.Router) {
	ctrl, err := rest.InitializeSchedulerController()
	if err != nil {
		fmt.Printf("Failed to initialize scheduler controller: %v\n", err)
		return
	}

	sr := r.PathPrefix("/scheduler").Subrouter()

	// Scheduler management endpoints
	sr.HandleFunc("", ctrl.CreateSchedulerForApplication).Methods(http.MethodPost)
	sr.HandleFunc("/code/{code}", ctrl.GetSchedulerByCode).Methods(http.MethodGet)
	sr.HandleFunc("/{id:[0-9]+}/status", ctrl.UpdateSchedulerStatus).Methods(http.MethodPut)
	sr.HandleFunc("/{id:[0-9]+}", ctrl.DeleteScheduler).Methods(http.MethodDelete)
	sr.HandleFunc("/application/{application_id:[0-9]+}", ctrl.GetApplicationSchedulers).Methods(http.MethodGet)
}
