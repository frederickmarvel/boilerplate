# Refactored REST Engine

This document explains the refactored REST engine architecture that demonstrates proper dependency injection and service-to-service communication patterns.

## Architecture Overview

The refactored REST engine follows these key principles:

1. **Dependency Injection**: Using Google Wire for automatic dependency injection
2. **Service Layer Pattern**: Services can call other services through proper dependencies
3. **Controller Pattern**: Controllers are thin layers that delegate to services
4. **Graceful Shutdown**: Server supports graceful shutdown with proper cleanup
5. **Modular Structure**: Each component has clear responsibilities

## Project Structure

```
engine/rest/
├── rest.go                    # Main server with graceful shutdown
├── controller/                # HTTP controllers
│   ├── application_controller.go
│   ├── application_controller_impl.go
│   ├── scheduler_controller.go
│   ├── scheduler_controller_impl.go
│   └── controllers.go         # Central controller container
└── routes/
    ├── routes.go              # Main route configuration
    └── v1/
        ├── routes.go          # V1 API routes
        ├── application.go     # Application endpoints
        └── scheduler.go       # Scheduler endpoints

injector/rest/
├── inject.go                  # Wire dependency definitions
└── wire_gen.go               # Generated wire code

src/service/
├── application_service.go
├── application_service_impl.go
├── application_service_params.go
├── scheduler_service.go       # New service that calls other services
├── scheduler_service_impl.go
└── scheduler_service_params.go
```

## Key Features Implemented

### 1. Service-to-Service Communication

The `SchedulerService` demonstrates how services can call other services:

```go
type SchedulerServiceImpl struct {
    repo               repository.SchedulerRepository
    applicationService ApplicationService // Dependency on another service
}

func (s *SchedulerServiceImpl) CreateSchedulerForApplication(ctx context.Context, params CreateSchedulerForApplicationParams) (*entity.Scheduler, error) {
    // Validate application exists by calling ApplicationService
    viewParams := ViewApplicationParams{
        ID:     params.ApplicationID,
        Expose: false,
    }
    
    err := s.applicationService.ViewApplication(ctx, viewParams)
    if err != nil {
        return nil, fmt.Errorf("application validation failed: %w", err)
    }

    // Create scheduler logic...
}
```

### 2. Dependency Injection with Wire

Controllers and services are automatically wired:

```go
// In injector/rest/inject.go
func InitializeSchedulerController() (controller.SchedulerController, error) {
    wire.Build(
        controller.NewSchedulerController,
        service.NewSchedulerService,
        service.NewApplicationService, // SchedulerService depends on ApplicationService
        repository.NewSchedulerRepository,
        repository.NewApplicationRepository,
        database.GetDB,
    )
    return nil, nil
}
```

### 3. Graceful Server Shutdown

The REST server supports graceful shutdown:

```go
func (s *Server) Start() error {
    server := &http.Server{
        Addr:         fmt.Sprintf(":%s", s.port),
        Handler:      handler,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Handle shutdown signals
    stop := make(chan os.Signal, 1)
    signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

    // Graceful shutdown with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    return server.Shutdown(ctx)
}
```

### 4. RESTful API Endpoints

#### Application Management
- `POST /v1/application` - Create application
- `GET /v1/application/{id}` - View application
- `PUT /v1/application/{id}/regenerate-key` - Regenerate API keys
- `PUT /v1/application/{id}/suspend` - Suspend application
- `PUT /v1/application/{id}/unsuspend` - Unsuspend application
- `POST /v1/application/{id}/allow-host` - Allow host access
- `DELETE /v1/application/{id}/disallow-host` - Remove host access

#### Scheduler Management
- `POST /v1/scheduler` - Create scheduler for application
- `GET /v1/scheduler/code/{code}` - Get scheduler by code
- `PUT /v1/scheduler/{id}/status` - Update scheduler status
- `DELETE /v1/scheduler/{id}` - Delete scheduler
- `GET /v1/scheduler/application/{application_id}` - Get application schedulers

## Usage Examples

### 1. Building the Application

```bash
# Build for Linux (production)
make build-linux

# Build for macOS (development)
make build-mac
```

### 2. Running the Server

```bash
# Run the REST server
./build/rest

# Or for development
go run engine/rest/rest.go
```

### 3. Testing the API

```bash
# Create an application
curl -X POST http://localhost:8080/v1/application \
  -H "Content-Type: application/json" \
  -d '{"name": "Test App", "totp_factor": 30}'

# Create a scheduler for the application
curl -X POST http://localhost:8080/v1/scheduler \
  -H "Content-Type: application/json" \
  -d '{
    "application_id": 1,
    "code": "daily-backup",
    "tag": "maintenance",
    "schedule": "0 0 2 * * *",
    "description": "Daily backup task"
  }'
```

### 4. Running the Service Integration Example

```bash
# Run the example that demonstrates service-to-service calls
go run examples/service_integration_example.go
```

## Development Workflow

### 1. Adding a New Service

1. Create the service interface in `src/service/`
2. Create the service implementation
3. Create service parameters
4. Update the injector in `injector/inject/inject.go`
5. Run `wire ./injector/inject` to regenerate dependencies

### 2. Adding a New Controller

1. Create the controller interface in `engine/rest/controller/`
2. Create the controller implementation
3. Update the REST injector in `injector/rest/inject.go`
4. Create routes in `engine/rest/routes/v1/`
5. Update the main routes file
6. Run `wire ./injector/rest` to regenerate dependencies

### 3. Wire Code Generation

```bash
# Generate dependency injection code
make injector

# Or manually:
wire ./injector/inject
wire ./injector/rest
```

## Benefits of This Architecture

1. **Testability**: Easy to mock services and test controllers independently
2. **Maintainability**: Clear separation of concerns
3. **Scalability**: Easy to add new services and controllers
4. **Flexibility**: Services can be composed and reused
5. **Type Safety**: Compile-time dependency validation
6. **Performance**: Minimal runtime overhead from dependency injection

## Migration from Old Architecture

The old architecture initialized controllers manually in routes. The new architecture:

1. Centralizes dependency management
2. Removes manual controller instantiation
3. Provides compile-time dependency validation
4. Enables service-to-service communication
5. Supports better testing practices

To migrate existing controllers:

1. Convert controller creation to use dependency injection
2. Update route handlers to use the injector
3. Move business logic from controllers to services
4. Update tests to use mocked dependencies
