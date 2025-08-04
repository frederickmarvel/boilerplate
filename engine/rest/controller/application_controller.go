package controller

import (
	"net/http"
)

type ApplicationController interface {
	CreateApplication(w http.ResponseWriter, r *http.Request)
	RegenerateKeyApplication(w http.ResponseWriter, r *http.Request)
	ViewApplication(w http.ResponseWriter, r *http.Request)
	SuspendApplication(w http.ResponseWriter, r *http.Request)
	UnsuspendApplication(w http.ResponseWriter, r *http.Request)
	AllowApplicationHost(w http.ResponseWriter, r *http.Request)
	DisallowApplicationHost(w http.ResponseWriter, r *http.Request)
}
