package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/service"
)

type SchedulerControllerImpl struct {
	schedulerService service.SchedulerService
}

func NewSchedulerController(schedulerService service.SchedulerService) SchedulerController {
	return &SchedulerControllerImpl{
		schedulerService: schedulerService,
	}
}

func (c *SchedulerControllerImpl) CreateSchedulerForApplication(w http.ResponseWriter, r *http.Request) {
	var request service.CreateSchedulerForApplicationParams
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	scheduler, err := c.schedulerService.CreateSchedulerForApplication(r.Context(), request)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create scheduler: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    scheduler,
	})
}

func (c *SchedulerControllerImpl) GetSchedulerByCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	code, exists := vars["code"]
	if !exists {
		http.Error(w, "Scheduler code is required", http.StatusBadRequest)
		return
	}

	params := service.GetSchedulerByCodeParams{
		Code: code,
	}

	scheduler, err := c.schedulerService.GetSchedulerByCode(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get scheduler: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    scheduler,
	})
}

func (c *SchedulerControllerImpl) UpdateSchedulerStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Scheduler ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid scheduler ID", http.StatusBadRequest)
		return
	}

	var request struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	params := service.UpdateSchedulerStatusParams{
		ID:       uint(id),
		IsActive: request.IsActive,
	}

	err = c.schedulerService.UpdateSchedulerStatus(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to update scheduler status: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Scheduler status updated successfully",
	})
}

func (c *SchedulerControllerImpl) DeleteScheduler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists {
		http.Error(w, "Scheduler ID is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid scheduler ID", http.StatusBadRequest)
		return
	}

	params := service.DeleteSchedulerParams{
		ID: uint(id),
	}

	err = c.schedulerService.DeleteScheduler(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete scheduler: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Scheduler deleted successfully",
	})
}

func (c *SchedulerControllerImpl) GetApplicationSchedulers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, exists := vars["application_id"]
	if !exists {
		http.Error(w, "Application ID is required", http.StatusBadRequest)
		return
	}

	applicationID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid application ID", http.StatusBadRequest)
		return
	}

	params := service.GetApplicationSchedulersParams{
		ApplicationID: uint(applicationID),
	}

	schedulers, err := c.schedulerService.GetApplicationSchedulers(r.Context(), params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get application schedulers: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    schedulers,
	})
}
