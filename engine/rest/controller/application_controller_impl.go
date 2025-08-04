package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/service"
)

type ApplicationControllerImpl struct {
	applicationService service.ApplicationService
}

func NewApplicationController(applicationService service.ApplicationService) ApplicationController {
	return &ApplicationControllerImpl{
		applicationService: applicationService,
	}
}

func (c *ApplicationControllerImpl) CreateApplication(w http.ResponseWriter, r *http.Request) {
	var request service.CreateApplicationParams
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	app, err := c.applicationService.CreateApplication(r.Context(), request)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create application: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    app,
	})
}

func (c *ApplicationControllerImpl) RegenerateKeyApplication(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Application ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid application ID", http.StatusBadRequest)
		return
	}

	params := service.RegenerateKeyApplicationParams{
		ID: uint(id),
	}

	app, err := c.applicationService.RegenerateKeyApplication(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to regenerate application key: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    app,
	})
}

func (c *ApplicationControllerImpl) ViewApplication(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Application ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid application ID", http.StatusBadRequest)
		return
	}

	expose := r.URL.Query().Get("expose") == "true"

	params := service.ViewApplicationParams{
		ID:     uint(id),
		Expose: expose,
	}

	err = c.applicationService.ViewApplication(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to view application: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Application details printed to console",
	})
}

func (c *ApplicationControllerImpl) SuspendApplication(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Application ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid application ID", http.StatusBadRequest)
		return
	}

	params := service.SuspendApplicationParams{
		ID: uint(id),
	}

	err = c.applicationService.SuspendApplication(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to suspend application: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Application suspended successfully",
	})
}

func (c *ApplicationControllerImpl) UnsuspendApplication(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Application ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid application ID", http.StatusBadRequest)
		return
	}

	params := service.UnsuspendApplicationParams{
		ID: uint(id),
	}

	err = c.applicationService.UnsuspendApplication(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to unsuspend application: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Application unsuspended successfully",
	})
}

func (c *ApplicationControllerImpl) AllowApplicationHost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Application ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid application ID", http.StatusBadRequest)
		return
	}

	var request service.AllowApplicationHostParams
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	request.ID = uint(id)

	err = c.applicationService.AllowApplicationHost(r.Context(), request)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to allow application host: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Application host allowed successfully",
	})
}

func (c *ApplicationControllerImpl) DisallowApplicationHost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Application ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid application ID", http.StatusBadRequest)
		return
	}

	var request service.DisallowApplicationHostParams
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	request.ID = uint(id)

	err = c.applicationService.DisallowApplicationHost(r.Context(), request)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to disallow application host: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Application host disallowed successfully",
	})
}
