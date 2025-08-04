package controller

import (
	"net/http"
)

type SchedulerController interface {
	CreateSchedulerForApplication(w http.ResponseWriter, r *http.Request)
	GetSchedulerByCode(w http.ResponseWriter, r *http.Request)
	UpdateSchedulerStatus(w http.ResponseWriter, r *http.Request)
	DeleteScheduler(w http.ResponseWriter, r *http.Request)
	GetApplicationSchedulers(w http.ResponseWriter, r *http.Request)
}
