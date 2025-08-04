package main

import (
	"context"
	"fmt"
	"log"

	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/injector/inject"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/service"

	// Import app and config for initialization
	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/app"
	_ "gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/config"
)

func main() {
	fmt.Println("Service Integration Example")
	fmt.Println("===========================")

	// Initialize application service
	appService, err := inject.InitializeApplicationService()
	if err != nil {
		log.Fatalf("Failed to initialize application service: %v", err)
	}

	// Initialize scheduler service (which depends on application service)
	schedulerService, err := inject.InitializeSchedulerService()
	if err != nil {
		log.Fatalf("Failed to initialize scheduler service: %v", err)
	}

	ctx := context.Background()

	// Example 1: Create an application
	fmt.Println("\n1. Creating a new application...")
	appParams := service.CreateApplicationParams{
		Name:       "Example App",
		TotpFactor: 30,
	}

	app, err := appService.CreateApplication(ctx, appParams)
	if err != nil {
		log.Printf("Failed to create application: %v", err)
		return
	}
	fmt.Printf("✓ Created application with ID: %d\n", app.ID)

	// Example 2: Create a scheduler for that application
	// This demonstrates how SchedulerService calls ApplicationService internally
	fmt.Println("\n2. Creating a scheduler for the application...")
	schedulerParams := service.CreateSchedulerForApplicationParams{
		ApplicationID: app.ID,
		Code:          "daily-cleanup",
		Tag:           "maintenance",
		Schedule:      "0 0 2 * * *", // Daily at 2 AM
		Description:   "Daily cleanup task",
	}

	scheduler, err := schedulerService.CreateSchedulerForApplication(ctx, schedulerParams)
	if err != nil {
		log.Printf("Failed to create scheduler: %v", err)
		return
	}
	fmt.Printf("✓ Created scheduler with code: %s\n", scheduler.Code)

	// Example 3: Get schedulers for the application
	fmt.Println("\n3. Getting schedulers for the application...")
	getSchedulersParams := service.GetApplicationSchedulersParams{
		ApplicationID: app.ID,
	}

	schedulers, err := schedulerService.GetApplicationSchedulers(ctx, getSchedulersParams)
	if err != nil {
		log.Printf("Failed to get schedulers: %v", err)
		return
	}
	fmt.Printf("✓ Found %d schedulers for the application\n", len(schedulers))

	// Example 4: Update scheduler status
	fmt.Println("\n4. Updating scheduler status...")
	updateParams := service.UpdateSchedulerStatusParams{
		ID:       scheduler.ID,
		IsActive: false,
	}

	err = schedulerService.UpdateSchedulerStatus(ctx, updateParams)
	if err != nil {
		log.Printf("Failed to update scheduler status: %v", err)
		return
	}
	fmt.Printf("✓ Scheduler status updated\n")

	fmt.Println("\n✅ Service integration example completed successfully!")
	fmt.Println("\nKey Points Demonstrated:")
	fmt.Println("- Services can call other services through dependency injection")
	fmt.Println("- SchedulerService depends on ApplicationService")
	fmt.Println("- All dependencies are properly wired using Google Wire")
	fmt.Println("- Services maintain separation of concerns while collaborating")
}
