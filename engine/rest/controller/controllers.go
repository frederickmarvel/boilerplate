package controller

// Controllers holds all the application controllers
type Controllers struct {
	Application ApplicationController
	Scheduler   SchedulerController
}

// NewControllers creates a new Controllers instance with all controllers
func NewControllers(
	applicationController ApplicationController,
	schedulerController SchedulerController,
) *Controllers {
	return &Controllers{
		Application: applicationController,
		Scheduler:   schedulerController,
	}
}
