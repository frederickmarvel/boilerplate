# Project Conventions and Patterns

This document summarizes the conventions and patterns used in this project, focusing on the `goose`, `grpc`, `routine`, and `rest` engines. It is intended for reuse in other repositories and as a reference for AI agents to understand, extend, and generate code that fits the project architecture.

---

## Folder Structure and Naming Conventions

The project uses a layered architecture with clear separation of concerns. Each layer has its own directory and naming convention:

```
engine/           # Entrypoints for each engine (rest, grpc, routine, goose)
  rest/           # REST API engine
    controller/   # REST controllers (interface + implementation)
    routes/       # Route definitions
    server/       # Server setup and lifecycle
  grpc/           # gRPC engine
  routine/        # Scheduled jobs engine
  goose/          # Database migration engine
injector/         # Dependency injection (Google Wire)
src/
  service/        # Business logic layer (interface + implementation)
  repository/     # Data access layer (interface + implementation)
  model/
    entity/       # GORM entities (database models)
  schema/
    migrations/   # Goose migration files
    seeder/       # Seeder files
```

**Naming conventions:**
- Interface: `*_controller.go`, `*_service.go`, `*_repository.go`
- Implementation: `*_controller_impl.go`, `*_service_impl.go`, `*_repository_impl.go`
- Entity: `snake_case.go` for each table/model
- Migration: `YYYYMMDDHHMMSS_description.go`
- Wire: `inject.go` (provider definitions), `wire_gen.go` (generated)

---

## 1. Engine Layer

Each engine is responsible for initializing the application in a specific mode (REST API, gRPC, scheduled jobs, or migrations). The entry file sets up dependencies and starts the main loop.

**Responsibilities:**
- Parse configuration and environment variables
- Initialize core dependencies (database, repositories, services, logger)
- Start the main server loop or scheduler

**Example (gRPC Engine):**
```go
// engine/grpc/grpc.go
func initializeGRPCEngine() (*Engine, error) {
    db := database.GetDB() // Get DB connection
    userRepository := repository.NewUserRepository(db) // Data access
    userService := service.NewUserService(userRepository) // Business logic
    logger, _ := helpers.NewLogger(logConfig) // Logging
    engine := NewEngine(userService, logger) // Compose engine
    return engine, nil
}
```

**Best practices:**
- Keep engine files minimal; delegate logic to services/controllers.
- Use dependency injection for testability and extensibility.


---

## 2. Controller Pattern
type UserController interface {

Controllers handle HTTP/gRPC requests, validate input, and delegate to services. They are defined as interfaces for testability and extensibility.

**Location:** `engine/rest/controller/`

**Conventions:**
- Interface: `*_controller.go`
- Implementation: `*_controller_impl.go`
- Each method maps to a route or endpoint.
- Accepts request/response objects (e.g., `http.ResponseWriter`, `*http.Request`).

**Example:**
```go
// engine/rest/controller/user_controller.go
// Interface for user-related endpoints
type UserController interface {
    CreateOrUpdateUser(w http.ResponseWriter, r *http.Request)
    UserRegister(w http.ResponseWriter, r *http.Request)
    UserProfile(w http.ResponseWriter, r *http.Request)
    UserUpdateProfileResubmitKyc(w http.ResponseWriter, r *http.Request)
}
```

**Implementation Example:**
```go
// engine/rest/controller/user_controller_impl.go
type userController struct {
    userService service.UserService
}

func (c *userController) CreateOrUpdateUser(w http.ResponseWriter, r *http.Request) {
    // Parse input, call service, write response
}
```

**Best practices:**
- Keep controllers thin; move business logic to services.
- Validate input and handle errors consistently.


---

## 3. Service Pattern
type UserService interface {

Services encapsulate business logic and orchestrate calls to repositories and other services. They are defined as interfaces for testability and extensibility.

**Location:** `src/service/`

**Conventions:**
- Interface: `*_service.go`
- Implementation: `*_service_impl.go`
- Methods use `context.Context` for request-scoped values and cancellation.
- Operate on entities and DTOs.

**Example:**
```go
// src/service/user_service.go
type UserService interface {
    CreateOrUpdateUser(ctx context.Context, params CreateUserParams) (*entity.UserMaster, error)
    Register(ctx context.Context, params RegisterUserParams, userID uint) (*entity.UserKyc, error)
    // ...other methods...
}
```

**Implementation Example:**
```go
// src/service/user_service_impl.go
type userService struct {
    userRepo repository.UserRepository
}

func (s *userService) CreateOrUpdateUser(ctx context.Context, params CreateUserParams) (*entity.UserMaster, error) {
    // Business logic, validation, call repo
}
```

**Best practices:**
- Keep services stateless where possible.
- Handle transactions and business rules here.


---

## 4. Repository Pattern
type UserRepository interface {

Repositories abstract data access and encapsulate all database operations. They are defined as interfaces for testability and to allow swapping implementations.

**Location:** `src/repository/`

**Conventions:**
- Interface: `*_repository.go`
- Implementation: `*_repository_impl.go`
- Methods use `context.Context` and operate on entities.
- May embed base repository interfaces for common CRUD/transaction logic.

**Example:**
```go
// src/repository/user_repository.go
type UserRepository interface {
    Create(ctx context.Context, user *entity.UserMaster) error
    FindByID(ctx context.Context, id uint) (*entity.UserMaster, error)
    // ...other methods...
}
```

**Implementation Example:**
```go
// src/repository/user_repository_impl.go
type userRepository struct {
    db *gorm.DB
}

func (r *userRepository) Create(ctx context.Context, user *entity.UserMaster) error {
    return r.db.WithContext(ctx).Create(user).Error
}
```

**Best practices:**
- Never expose ORM or SQL details outside the repository.
- Use transactions for multi-step operations.


---

## 5. Entity Pattern
type UserMaster struct {

Entities represent database tables and are defined as Go structs with GORM tags for ORM mapping.

**Location:** `src/model/entity/`

**Conventions:**
- One struct per table/model.
- Use GORM struct tags for column mapping, types, constraints, and indexes.
- Enum types and constants for status fields and other enums.

**Example:**
```go
// src/model/entity/user_master.go
type UserMaster struct {
    ID             uint      `json:"id" gorm:"primaryKey"`
    Email          string    `json:"email" gorm:"column:email;type:varchar(255);not null;index"`
    Status         Status    `json:"status" gorm:"column:status;type:enum('ACTIVE','INACTIVE','PENDING','SUSPENDED');not null;index"`
    // ...other fields...
}

// Enum for status
type Status string
const (
    StatusActive    Status = "ACTIVE"
    StatusInactive  Status = "INACTIVE"
    StatusSuspended Status = "SUSPENDED"
)
```

**Best practices:**
- Use pointer types for nullable fields.
- Add comments for each field.


---

## 6. Migration Pattern (Goose)

Migrations are managed using Goose and written as Go files. Each migration registers `up` and `down` functions for schema changes.

**Location:** `src/schema/migrations/`

**Conventions:**
- Filename: `YYYYMMDDHHMMSS_description.go`
- Register migration in `init()` using `goose.AddMigration(upFn, downFn)`
- Use GORM’s `AutoMigrate` for schema creation and `Migrator().DropTable` for rollback.

**Example:**
```go
// src/schema/migrations/20250702000001_user_master.go
func upUserMaster(tx *sql.Tx) error {
    db := database.GetDB()
    err := db.Set("gorm:table_options", TABLE_OPTIONS).AutoMigrate(&entity.UserMaster{})
    return err
}

func downUserMaster(tx *sql.Tx) error {
    db := database.GetDB()
    return db.Migrator().DropTable(&entity.UserMaster{})
}
```

**Best practices:**
- Keep migrations idempotent and backward compatible.
- Use Goose CLI for migration management.


---

## 7. Injection Pattern (Wire)

Dependency injection is managed using Google Wire. Providers are defined for each dependency, and build functions specify the dependency graph. Wire generates code to wire everything together at compile time.

**Location:** `injector/rest/inject.go`, `injector/rest/wire_gen.go`

**Conventions:**
- Provider functions: `NewXxx()` for each dependency.
- Build functions: `InitializeXxxController()` for each controller.
- Generated code: `wire_gen.go` (do not edit manually).

**Example:**
```go
// injector/rest/inject.go
func InitializeUserController() (controller.UserController, error) {
    wire.Build(
        controller.NewUserController,
        service.NewUserService,
        repository.NewUserRepository,
        database.GetDB,
        // ...other providers...
    )
    return nil, nil
}
```

**Best practices:**
- Use provider functions for all dependencies.
- Keep build functions focused and composable.


---


## Best Practices & Extensibility

- **Error Handling:**
  - Always return errors from service/repository methods; handle and log them in controllers.
  - Use custom error types for business logic errors.
- **Testing:**
  - Use interfaces for all layers to enable mocking.
  - Write unit tests for services and repositories.
- **Extending the Project:**
  - To add a new feature, create new entity, repository, service, and controller files following the naming conventions.
  - Register new migrations for schema changes.
  - Add new providers and build functions for dependency injection.
- **Documentation:**
  - Add comments to all exported types and methods.
  - Document API endpoints and business rules in controller/service files.

---

## Glossary for AI Agents

| Concept         | Code Location/Pattern                                  | Description |
|-----------------|--------------------------------------------------------|-------------|
| Engine          | `engine/{rest,grpc,routine,goose}/*.go`                | Entrypoint for each mode |
| Controller      | `engine/rest/controller/*_controller.go`               | Interface for HTTP endpoints |
| Controller Impl | `engine/rest/controller/*_controller_impl.go`          | Implementation of controller |
| Service         | `src/service/*_service.go`                             | Business logic interface |
| Service Impl    | `src/service/*_service_impl.go`                        | Implementation of service |
| Repository      | `src/repository/*_repository.go`                       | Data access interface |
| Repository Impl | `src/repository/*_repository_impl.go`                  | Implementation of repository |
| Entity          | `src/model/entity/*.go`                                | GORM model struct |
| Migration       | `src/schema/migrations/YYYYMMDDHHMMSS_*.go`            | Goose migration file |
| Injection       | `injector/rest/inject.go`, `injector/rest/wire_gen.go` | Wire provider/build functions |

---

This markdown can be reused as a convention reference for similar Go projects using goose, grpc, routine, rest, and wire-based dependency injection. It is designed to be both human-readable and machine-parseable for AI agents.

---

## Required .env Variables

The following environment variables are required for the project to run. Grouped by component:

| Variable                | Description / Usage                        | Component(s)         |
|-------------------------|--------------------------------------------|---------------------|
| DATABASE_URL            | DB connection string (for goose, GORM)     | goose, rest, grpc, routine, admin_rest |
| DB_HOST                 | DB host                                    | goose, rest, grpc, routine, admin_rest |
| DB_PORT                 | DB port                                    | goose, rest, grpc, routine, admin_rest |
| DB_NAME                 | DB name                                    | goose, rest, grpc, routine, admin_rest |
| DB_USER                 | DB username                                | goose, rest, grpc, routine, admin_rest |
| DB_PASS                 | DB password                                | goose, rest, grpc, routine, admin_rest |
| DB_MIGRATION            | Path to migration files                    | goose              |
| DB_SEED                 | Path to seeder files                       | goose              |
| GOOSE_DRIVER            | DB driver for goose (e.g., mysql)          | goose              |
| GOOSE_DBSTRING          | DB string for goose                        | goose              |
| GRPC_PORT               | gRPC server port                           | grpc               |
| REST_PORT               | REST server port                           | rest               |
| ADMIN_PORT              | Admin REST server port                     | admin_rest         |
| LOG_PATH                | Log directory                              | all                |
| LOG_NAME                | Log file name                              | all                |
| LOG_OUTPUT              | Log output (console/file/both)             | all                |
| LOG_FORMAT              | Log format (json/text)                     | all                |
| LOG_LEVEL               | Log level (info/debug/warn/error)          | all                |
| LOG_FILE_PATH           | Log file path                              | all                |
| SENTRY_DSN              | Sentry DSN for error tracking              | all                |
| PRIVY_URL               | Privy integration URL                      | rest, grpc, admin_rest |
| PRIVY_API_KEY           | Privy API key                              | rest, grpc, admin_rest |
| PRIVY_API_SECRET        | Privy API secret                           | rest, grpc, admin_rest |
| PRIVY_CLIENT_ID         | Privy client ID                            | rest, grpc, admin_rest |
| PRIVY_CLIENT_SECRET     | Privy client secret                        | rest, grpc, admin_rest |
| MODE                    | Application mode (development/production)  | all                |
| CA_CERT                 | CA certificate path (optional, DB SSL)     | goose, rest, grpc, routine, admin_rest |
| CLIENT_CERT             | Client certificate path (optional, DB SSL) | goose, rest, grpc, routine, admin_rest |
| CLIENT_KEY              | Client key path (optional, DB SSL)         | goose, rest, grpc, routine, admin_rest |

**Note:**
- Some variables are optional or only required for specific features (e.g., Sentry, Privy, DB SSL).
- See the sample `.env` file for example values.

---

## Required Makefile Targets

The Makefile should provide targets for common development, build, and deployment tasks. Typical targets include:

| Target         | Description |
|----------------|-------------|
| build          | Build all engines (rest, grpc, routine, admin_rest, goose) |
| run            | Run the main application (default: rest) |
| run-rest       | Run the REST API engine |
| run-grpc       | Run the gRPC engine |
| run-routine    | Run the routine/scheduler engine |
| run-admin-rest | Run the admin REST engine |
| migrate-up     | Run goose migrations up |
| migrate-down   | Run goose migrations down |
| migrate-status | Show migration status |
| seed           | Run database seeders |
| test           | Run all tests |
| lint           | Run linter |
| clean          | Remove build artifacts |

**Example Makefile snippet:**
```makefile
build:
    go build -o build/rest/engine-rest ./engine/rest
    go build -o build/grpc/engine-grpc ./engine/grpc
    go build -o build/routine/engine-routine ./engine/routine
    go build -o build/admin_rest/engine-admin-rest ./engine/admin_rest
    go build -o build/goose/engine-goose ./engine/goose

run-rest:
    ./build/rest/engine-rest

run-grpc:
    ./build/grpc/engine-grpc

run-routine:
    ./build/routine/engine-routine

run-admin-rest:
    ./build/admin_rest/engine-admin-rest

migrate-up:
    ./build/goose/engine-goose up

migrate-down:
    ./build/goose/engine-goose down

migrate-status:
    ./build/goose/engine-goose status

seed:
    ./build/goose/engine-goose seed

test:
    go test ./...

lint:
    golangci-lint run ./...

clean:
    rm -rf build/
```

**Note:**
- Adjust target names and paths as needed for your project structure.
- Ensure all engines and migration tools are built and runnable from the Makefile.

---
