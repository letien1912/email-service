# Email Service V1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a runnable Go HTTP service that manages one system-level SMTP email configuration, sends email through the active healthy config, stores data in PostgreSQL, and records delivery attempts.

**Architecture:** Use a layered single service with HTTP handlers, service-layer business logic, repositories for PostgreSQL, and provider strategies for email delivery. V1 implements only system-level SMTP, while the schema and interfaces leave room for enterprise, organization, and Microsoft Graph later.

**Tech Stack:** Go 1.25, Gin, pgx, PostgreSQL, goose, uuid, validator, testify, Viper, slog, net/smtp.

---

## Progress Tracker

- [x] Task 1: Baseline project cleanup and dependency explanation
- [x] Task 2: Configuration model
- [ ] Task 3: HTTP server and health endpoints
- [ ] Task 4: PostgreSQL connection pool
- [ ] Task 5: Database migrations
- [ ] Task 6: Domain models
- [ ] Task 7: Repository pattern for email configurations
- [ ] Task 8: Service layer for config management
- [ ] Task 9: Admin HTTP endpoints
- [ ] Task 10: Provider strategy and SMTP sender
- [ ] Task 11: Send email use case
- [ ] Task 12: Delivery attempt logging and failure tracking
- [ ] Task 13: Integration tests and manual run guide

## File Structure

Create or modify these files:

- Modify: `go.mod`
- Modify: `.env`
- Modify: `cmd/server/main.go`
- Modify: `internal/config/config.go`
- Modify: `internal/bootstrap/config.go`
- Modify: `internal/bootstrap/logger.go`
- Create: `internal/bootstrap/database.go`
- Create: `internal/bootstrap/router.go`
- Create: `internal/bootstrap/server.go`
- Create: `internal/http/response.go`
- Create: `internal/http/health_handler.go`
- Create: `internal/http/email_config_handler.go`
- Create: `internal/http/email_send_handler.go`
- Create: `internal/emailconfig/model.go`
- Create: `internal/emailconfig/repository.go`
- Create: `internal/emailconfig/postgres_repository.go`
- Create: `internal/emailconfig/service.go`
- Create: `internal/email/model.go`
- Create: `internal/email/repository.go`
- Create: `internal/email/postgres_repository.go`
- Create: `internal/email/service.go`
- Create: `internal/provider/provider.go`
- Create: `internal/provider/smtp_provider.go`
- Create: `migrations/202605300001_create_email_configurations.sql`
- Create: `migrations/202605300002_create_email_delivery_attempts.sql`
- Create: `README.md`

---

## Task 1: Baseline Project Cleanup And Dependency Explanation

**Purpose:** Make the module dependency list intentional and teach why each library exists.

**Design pattern:** None yet. This task prepares the project.

**Dependency strategy:**

- Keep `github.com/spf13/viper` now because existing code imports it.
- Add each new library in the task where it is first imported.
- Run `go mod tidy` after adding or removing imports.
- Do not keep unused runtime dependencies in `go.mod`; Go will remove them during `go mod tidy`.

**Files:**

- Modify: `go.mod`
- Modify: `go.sum`

- [x] **Step 1: Explain current dependencies**

Read `go.mod`. The project currently has `viper` and its indirect dependencies. `viper` stays because it already loads `.env` and environment variables.

- [x] **Step 2: Learn why unused dependencies should not stay in `go.mod`**

Do not add Gin, pgx, goose, uuid, or testify permanently until code imports them. If they are added early, `go mod tidy` removes them because unused modules are not part of the build graph.

- [x] **Step 3: Record planned libraries**

Planned libraries and first-use tasks:

- `github.com/gin-gonic/gin`: Task 3, HTTP routing and JSON request binding.
- `github.com/jackc/pgx/v5`: Task 4, PostgreSQL connection pool.
- `github.com/pressly/goose/v3`: Task 5, database migrations.
- `github.com/google/uuid`: Task 6, UUID domain IDs.
- `github.com/stretchr/testify`: Task 8, readable unit tests.

- [x] **Step 4: Tidy module**

Run:

```bash
go mod tidy
```

Expected: command succeeds and `go.sum` is updated.

- [x] **Step 5: Verify baseline**

Run:

```bash
go test ./...
```

Expected: tests pass or output says there are no test files.

---

## Task 2: Configuration Model

**Purpose:** Make app startup configurable for HTTP and PostgreSQL.

**Design pattern:** Configuration object. The rest of the app depends on one typed config structure instead of reading environment variables directly. In this project, the source of truth uses flat env-style keys, while grouped config types keep related settings together.

**Files:**

- Modify: `internal/config/config.go`
- Modify: `internal/bootstrap/config.go`
- Modify: `.env`

- [x] **Step 1: Define required configuration**

Use these environment variables:

```env
APP_ENV=development
SERVER_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/email_service?sslmode=disable
SMTP_FAILURE_THRESHOLD=3
```

- [x] **Step 2: Update config structs**

Change `internal/config/config.go` so the config shape is:

```go
type AppConfig struct {
	Env      string         `mapstructure:"APP_ENV"`
	Server   ServerConfig   `mapstructure:",squash"`
	Database DatabaseConfig `mapstructure:",squash"`
	Email    EmailConfig    `mapstructure:",squash"`
}

type ServerConfig struct {
	Port int `mapstructure:"SERVER_PORT"`
}

type DatabaseConfig struct {
	URL string `mapstructure:"DATABASE_URL"`
}

type EmailConfig struct {
	SMTPFailureThreshold int `mapstructure:"SMTP_FAILURE_THRESHOLD"`
}
```

- [x] **Step 3: Add defaults and env bindings**

Set defaults:

```go
viper.SetDefault("APP_ENV", "development")
viper.SetDefault("SERVER_PORT", 8080)
viper.SetDefault("SMTP_FAILURE_THRESHOLD", 3)
```

Bind:

```go
_ = viper.BindEnv("APP_ENV")
_ = viper.BindEnv("SERVER_PORT")
_ = viper.BindEnv("DATABASE_URL")
_ = viper.BindEnv("SMTP_FAILURE_THRESHOLD")
```

- [x] **Step 4: Validate config**

Return an error when:

- `DATABASE_URL` is empty.
- `SERVER_PORT` is less than `1` or greater than `65535`.
- `SMTP_FAILURE_THRESHOLD` is less than `1`.

- [x] **Step 5: Run tests/build**

Run:

```bash
go test ./...
go run ./cmd/server
```

Expected: the app loads config and exits only if the database URL is missing or invalid.

---

## Task 3: HTTP Server And Health Endpoints

**Purpose:** Make the service runnable over HTTP before adding database behavior.

**Design pattern:** Handler separation. HTTP handlers should be thin and should not own business logic.

**Library introduced:** `gin` for route registration, middleware, JSON response writing, and request binding.

**Files:**

- Create: `internal/http/response.go`
- Create: `internal/http/health_handler.go`
- Create: `internal/bootstrap/router.go`
- Create: `internal/bootstrap/server.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Add API response envelope**

Create `internal/http/response.go`:

```go
package http

type Response struct {
	Success bool        `json:"success"`
	Data    any         `json:"data"`
	Error   *ErrorBody  `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(data any) Response {
	return Response{Success: true, Data: data, Error: nil}
}

func Fail(code string, message string) Response {
	return Response{Success: false, Data: nil, Error: &ErrorBody{Code: code, Message: message}}
}
```

- [ ] **Step 2: Add health handler**

Create `internal/http/health_handler.go`:

```go
package http

import "github.com/gin-gonic/gin"

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Healthz(c *gin.Context) {
	c.JSON(200, OK(gin.H{"status": "ok"}))
}
```

- [ ] **Step 3: Add router wiring**

Create `internal/bootstrap/router.go`:

```go
package bootstrap

import (
	"github.com/gin-gonic/gin"
	apihttp "github.com/letien1912/email-service/internal/http"
)

func NewRouter(env string) *gin.Engine {
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	healthHandler := apihttp.NewHealthHandler()
	router.GET("/healthz", healthHandler.Healthz)

	return router
}
```

- [ ] **Step 4: Add HTTP server runner**

Create `internal/bootstrap/server.go`:

```go
package bootstrap

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
)

func RunHTTPServer(router *gin.Engine, port int) error {
	addr := fmt.Sprintf(":%d", port)
	slog.Info("Starting HTTP server", "addr", addr)
	return router.Run(addr)
}
```

- [ ] **Step 5: Update main**

Modify `cmd/server/main.go`:

```go
package main

import "github.com/letien1912/email-service/internal/bootstrap"

func main() {
	bootstrap.InitLogger("development")

	cfg := bootstrap.LoadConfig()
	bootstrap.InitLogger(cfg.App.Env)

	router := bootstrap.NewRouter(cfg.App.Env)
	if err := bootstrap.RunHTTPServer(router, cfg.Server.Port); err != nil {
		panic(err)
	}
}
```

- [ ] **Step 6: Verify endpoint**

Run:

```bash
go run ./cmd/server
```

In another terminal:

```bash
curl -s http://localhost:8080/healthz
```

Expected:

```json
{"success":true,"data":{"status":"ok"},"error":null}
```

---

## Task 4: PostgreSQL Connection Pool

**Purpose:** Connect the service to PostgreSQL and expose readiness.

**Design pattern:** Dependency injection. Create shared infrastructure once at startup and pass it into handlers/services.

**Library introduced:** `pgxpool` from `github.com/jackc/pgx/v5/pgxpool` for production-ready PostgreSQL pooling.

**Files:**

- Create: `internal/bootstrap/database.go`
- Modify: `internal/http/health_handler.go`
- Modify: `internal/bootstrap/router.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Add database bootstrap**

Create `internal/bootstrap/database.go`:

```go
package bootstrap

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDatabasePool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("database: create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: ping: %w", err)
	}

	return pool, nil
}
```

- [ ] **Step 2: Add readiness handler**

Update `HealthHandler` to hold a database ping function:

```go
type HealthHandler struct {
	pingDatabase func(ctx context.Context) error
}
```

Add:

```go
func (h *HealthHandler) Readyz(c *gin.Context) {
	if err := h.pingDatabase(c.Request.Context()); err != nil {
		c.JSON(503, Fail("database_unavailable", "database is not ready"))
		return
	}

	c.JSON(200, OK(gin.H{"status": "ready"}))
}
```

- [ ] **Step 3: Wire database into router**

Change `NewRouter` to accept `pool *pgxpool.Pool`, create a health handler with `pool.Ping`, and register:

```go
router.GET("/readyz", healthHandler.Readyz)
```

- [ ] **Step 4: Wire database into main**

In `cmd/server/main.go`, create a context, open the pool, defer close, then pass the pool to `NewRouter`.

- [ ] **Step 5: Verify readiness**

Run PostgreSQL locally, then:

```bash
go run ./cmd/server
curl -s http://localhost:8080/readyz
```

Expected:

```json
{"success":true,"data":{"status":"ready"},"error":null}
```

---

## Task 5: Database Migrations

**Purpose:** Create versioned PostgreSQL schema.

**Design pattern:** Database as contract. Critical business rules should be enforced by constraints where PostgreSQL can enforce them cleanly.

**Library introduced:** `goose` for repeatable schema migrations.

**Files:**

- Create: `migrations/202605300001_create_email_configurations.sql`
- Create: `migrations/202605300002_create_email_delivery_attempts.sql`

- [ ] **Step 1: Create email configuration migration**

Create `migrations/202605300001_create_email_configurations.sql`:

```sql
-- +goose Up
CREATE TABLE email_configurations (
    id uuid PRIMARY KEY,
    scope_type text NOT NULL,
    enterprise_id uuid NULL,
    organization_id uuid NULL,
    provider_type text NOT NULL,
    name text NOT NULL,
    from_email text NOT NULL,
    from_name text NOT NULL,
    enabled boolean NOT NULL DEFAULT false,
    status text NOT NULL,
    failure_count integer NOT NULL DEFAULT 0,
    last_error text NULL,
    last_checked_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT email_configurations_scope_type_check CHECK (scope_type IN ('system', 'enterprise', 'organization')),
    CONSTRAINT email_configurations_provider_type_check CHECK (provider_type IN ('smtp', 'graph')),
    CONSTRAINT email_configurations_status_check CHECK (status IN ('active', 'unhealthy', 'disabled')),
    CONSTRAINT email_configurations_failure_count_check CHECK (failure_count >= 0),
    CONSTRAINT email_configurations_enabled_status_check CHECK (enabled = false OR status <> 'disabled'),
    CONSTRAINT email_configurations_scope_shape_check CHECK (
        (scope_type = 'system' AND enterprise_id IS NULL AND organization_id IS NULL)
        OR (scope_type = 'enterprise' AND enterprise_id IS NOT NULL AND organization_id IS NULL)
        OR (scope_type = 'organization' AND enterprise_id IS NOT NULL AND organization_id IS NOT NULL)
    )
);

CREATE UNIQUE INDEX email_configurations_one_enabled_system_idx
    ON email_configurations (scope_type)
    WHERE enabled = true AND scope_type = 'system';

CREATE UNIQUE INDEX email_configurations_one_enabled_enterprise_idx
    ON email_configurations (enterprise_id)
    WHERE enabled = true AND scope_type = 'enterprise';

CREATE UNIQUE INDEX email_configurations_one_enabled_organization_idx
    ON email_configurations (organization_id)
    WHERE enabled = true AND scope_type = 'organization';

CREATE TABLE smtp_configurations (
    email_configuration_id uuid PRIMARY KEY REFERENCES email_configurations(id) ON DELETE CASCADE,
    host text NOT NULL,
    port integer NOT NULL,
    username text NOT NULL,
    password_encrypted text NOT NULL,
    use_tls boolean NOT NULL,
    start_tls boolean NOT NULL,
    CONSTRAINT smtp_configurations_port_check CHECK (port BETWEEN 1 AND 65535)
);

CREATE TABLE graph_configurations (
    email_configuration_id uuid PRIMARY KEY REFERENCES email_configurations(id) ON DELETE CASCADE,
    tenant_id text NOT NULL,
    client_id text NOT NULL,
    client_secret_encrypted text NOT NULL,
    sender_user_id text NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS graph_configurations;
DROP TABLE IF EXISTS smtp_configurations;
DROP INDEX IF EXISTS email_configurations_one_enabled_organization_idx;
DROP INDEX IF EXISTS email_configurations_one_enabled_enterprise_idx;
DROP INDEX IF EXISTS email_configurations_one_enabled_system_idx;
DROP TABLE IF EXISTS email_configurations;
```

- [ ] **Step 2: Create delivery attempt migration**

Create `migrations/202605300002_create_email_delivery_attempts.sql`:

```sql
-- +goose Up
CREATE TABLE email_delivery_attempts (
    id uuid PRIMARY KEY,
    email_configuration_id uuid NULL REFERENCES email_configurations(id),
    provider_type text NULL,
    from_email text NOT NULL,
    to_emails text[] NOT NULL,
    subject text NOT NULL,
    status text NOT NULL,
    error_message text NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT email_delivery_attempts_provider_type_check CHECK (provider_type IS NULL OR provider_type IN ('smtp', 'graph')),
    CONSTRAINT email_delivery_attempts_status_check CHECK (status IN ('sent', 'failed', 'skipped_no_config'))
);

CREATE INDEX email_delivery_attempts_config_created_at_idx
    ON email_delivery_attempts (email_configuration_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS email_delivery_attempts;
```

- [ ] **Step 3: Run migrations**

Run:

```bash
goose -dir migrations postgres "$DATABASE_URL" up
```

Expected: migrations apply successfully.

---

## Task 6: Domain Models

**Purpose:** Represent business concepts in Go before wiring persistence or HTTP.

**Design pattern:** Domain model. Keep business fields independent from request JSON and database row details.

**Files:**

- Create: `internal/emailconfig/model.go`
- Create: `internal/email/model.go`

- [ ] **Step 1: Add email configuration domain model**

Create `internal/emailconfig/model.go` with constants for scope, provider type, and status:

```go
package emailconfig

import (
	"time"

	"github.com/google/uuid"
)

type ScopeType string
type ProviderType string
type Status string

const (
	ScopeSystem       ScopeType = "system"
	ScopeEnterprise   ScopeType = "enterprise"
	ScopeOrganization ScopeType = "organization"

	ProviderSMTP  ProviderType = "smtp"
	ProviderGraph ProviderType = "graph"

	StatusActive    Status = "active"
	StatusUnhealthy Status = "unhealthy"
	StatusDisabled  Status = "disabled"
)

type EmailConfiguration struct {
	ID            uuid.UUID
	ScopeType     ScopeType
	EnterpriseID  *uuid.UUID
	OrganizationID *uuid.UUID
	ProviderType  ProviderType
	Name          string
	FromEmail     string
	FromName      string
	Enabled       bool
	Status        Status
	FailureCount  int
	LastError     *string
	LastCheckedAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	SMTP          *SMTPConfiguration
}

type SMTPConfiguration struct {
	EmailConfigurationID uuid.UUID
	Host                 string
	Port                 int
	Username             string
	PasswordEncrypted    string
	UseTLS               bool
	StartTLS             bool
}
```

- [ ] **Step 2: Add email send domain model**

Create `internal/email/model.go`:

```go
package email

import (
	"time"

	"github.com/google/uuid"
	"github.com/letien1912/email-service/internal/emailconfig"
)

type SendRequest struct {
	ToEmails []string
	Subject  string
	TextBody string
	HTMLBody string
}

type DeliveryAttemptStatus string

const (
	DeliverySent            DeliveryAttemptStatus = "sent"
	DeliveryFailed          DeliveryAttemptStatus = "failed"
	DeliverySkippedNoConfig DeliveryAttemptStatus = "skipped_no_config"
)

type DeliveryAttempt struct {
	ID                   uuid.UUID
	EmailConfigurationID *uuid.UUID
	ProviderType         *emailconfig.ProviderType
	FromEmail            string
	ToEmails             []string
	Subject              string
	Status               DeliveryAttemptStatus
	ErrorMessage          *string
	CreatedAt            time.Time
}
```

- [ ] **Step 3: Run tests**

Run:

```bash
go test ./...
```

Expected: build succeeds.

---

## Task 7: Repository Pattern For Email Configurations

**Purpose:** Hide PostgreSQL details behind a small interface.

**Design pattern:** Repository pattern. The service layer calls repository methods and does not know SQL details.

**Files:**

- Create: `internal/emailconfig/repository.go`
- Create: `internal/emailconfig/postgres_repository.go`

- [ ] **Step 1: Define repository interface**

Create `internal/emailconfig/repository.go`:

```go
package emailconfig

import (
	"context"

	"github.com/google/uuid"
)

type CreateSMTPInput struct {
	Name              string
	FromEmail         string
	FromName          string
	Host              string
	Port              int
	Username          string
	PasswordEncrypted string
	UseTLS            bool
	StartTLS          bool
}

type Repository interface {
	CreateSystemSMTP(ctx context.Context, input CreateSMTPInput) (*EmailConfiguration, error)
	List(ctx context.Context) ([]EmailConfiguration, error)
	FindActiveSystem(ctx context.Context) (*EmailConfiguration, error)
	Enable(ctx context.Context, id uuid.UUID) (*EmailConfiguration, error)
	Disable(ctx context.Context, id uuid.UUID) (*EmailConfiguration, error)
	RecordFailure(ctx context.Context, id uuid.UUID, message string, threshold int) error
	RecordSuccess(ctx context.Context, id uuid.UUID) error
}
```

- [ ] **Step 2: Implement PostgreSQL repository skeleton**

Create `internal/emailconfig/postgres_repository.go` with:

```go
package emailconfig

import "github.com/jackc/pgx/v5/pgxpool"

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}
```

- [ ] **Step 3: Implement create/list/find/enable/disable**

Implement repository methods with SQL.

Important transaction rule for `Enable`:

```sql
UPDATE email_configurations
SET enabled = false, updated_at = now()
WHERE scope_type = 'system' AND enabled = true;
```

Then:

```sql
UPDATE email_configurations
SET enabled = true, status = 'active', updated_at = now()
WHERE id = $1 AND scope_type = 'system'
RETURNING ...
```

Both statements must run in one transaction.

- [ ] **Step 4: Run tests/build**

Run:

```bash
go test ./...
```

Expected: build succeeds.

---

## Task 8: Service Layer For Config Management

**Purpose:** Put business rules outside handlers.

**Design pattern:** Service layer. Handlers parse HTTP, services make decisions, repositories persist data.

**Files:**

- Create: `internal/emailconfig/service.go`

- [ ] **Step 1: Define service**

Create `internal/emailconfig/service.go`:

```go
package emailconfig

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateSystemSMTP(ctx context.Context, input CreateSMTPInput) (*EmailConfiguration, error) {
	if input.Port < 1 || input.Port > 65535 {
		return nil, fmt.Errorf("smtp port must be between 1 and 65535")
	}

	return s.repository.CreateSystemSMTP(ctx, input)
}

func (s *Service) List(ctx context.Context) ([]EmailConfiguration, error) {
	return s.repository.List(ctx)
}

func (s *Service) Enable(ctx context.Context, id uuid.UUID) (*EmailConfiguration, error) {
	return s.repository.Enable(ctx, id)
}

func (s *Service) Disable(ctx context.Context, id uuid.UUID) (*EmailConfiguration, error) {
	return s.repository.Disable(ctx, id)
}
```

- [ ] **Step 2: Add unit tests for validation**

Create `internal/emailconfig/service_test.go` and test that invalid ports are rejected before calling the repository.

- [ ] **Step 3: Run tests**

Run:

```bash
go test ./internal/emailconfig
```

Expected: tests pass.

---

## Task 9: Admin HTTP Endpoints

**Purpose:** Expose create/list/enable/disable over HTTP.

**Design pattern:** DTO mapping. Request/response structs should be separate from domain models.

**Library used:** Gin binding and validation tags.

**Files:**

- Create: `internal/http/email_config_handler.go`
- Modify: `internal/bootstrap/router.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Add request DTO**

Create `internal/http/email_config_handler.go` with:

```go
type CreateSMTPConfigRequest struct {
	Name      string `json:"name" binding:"required"`
	FromEmail string `json:"from_email" binding:"required,email"`
	FromName  string `json:"from_name" binding:"required"`
	Host      string `json:"host" binding:"required"`
	Port      int    `json:"port" binding:"required,min=1,max=65535"`
	Username  string `json:"username" binding:"required"`
	Password  string `json:"password" binding:"required"`
	UseTLS    bool   `json:"use_tls"`
	StartTLS  bool   `json:"start_tls"`
}
```

- [ ] **Step 2: Add handler methods**

Implement:

- `CreateSystemSMTP`
- `List`
- `Enable`
- `Disable`

Each method should return the API envelope from `response.go`.

- [ ] **Step 3: Wire routes**

Register:

```go
admin := router.Group("/v1/admin")
admin.POST("/email-configs/smtp", emailConfigHandler.CreateSystemSMTP)
admin.GET("/email-configs", emailConfigHandler.List)
admin.POST("/email-configs/:id/enable", emailConfigHandler.Enable)
admin.POST("/email-configs/:id/disable", emailConfigHandler.Disable)
```

- [ ] **Step 4: Manually test create/list**

Run:

```bash
curl -s -X POST http://localhost:8080/v1/admin/email-configs/smtp \
  -H 'Content-Type: application/json' \
  -d '{"name":"Local SMTP","from_email":"noreply@example.com","from_name":"Email Service","host":"localhost","port":1025,"username":"dev","password":"dev","use_tls":false,"start_tls":false}'
```

Expected: a successful response containing the created config.

---

## Task 10: Provider Strategy And SMTP Sender

**Purpose:** Senders should be swappable: SMTP now, Graph later.

**Design pattern:** Strategy pattern. Each provider implements the same interface.

**Files:**

- Create: `internal/provider/provider.go`
- Create: `internal/provider/smtp_provider.go`

- [ ] **Step 1: Define provider interface**

Create `internal/provider/provider.go`:

```go
package provider

import (
	"context"

	"github.com/letien1912/email-service/internal/email"
	"github.com/letien1912/email-service/internal/emailconfig"
)

type Sender interface {
	Send(ctx context.Context, cfg emailconfig.EmailConfiguration, request email.SendRequest) error
}
```

- [ ] **Step 2: Implement SMTP sender**

Create `internal/provider/smtp_provider.go`:

```go
package provider

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/letien1912/email-service/internal/email"
	"github.com/letien1912/email-service/internal/emailconfig"
)

type SMTPSender struct{}

func NewSMTPSender() *SMTPSender {
	return &SMTPSender{}
}

func (s *SMTPSender) Send(ctx context.Context, cfg emailconfig.EmailConfiguration, request email.SendRequest) error {
	if cfg.SMTP == nil {
		return fmt.Errorf("smtp configuration is missing")
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	addr := fmt.Sprintf("%s:%d", cfg.SMTP.Host, cfg.SMTP.Port)
	auth := smtp.PlainAuth("", cfg.SMTP.Username, cfg.SMTP.PasswordEncrypted, cfg.SMTP.Host)
	body := request.TextBody
	if body == "" {
		body = request.HTMLBody
	}

	message := strings.Join([]string{
		fmt.Sprintf("From: %s <%s>", cfg.FromName, cfg.FromEmail),
		fmt.Sprintf("To: %s", strings.Join(request.ToEmails, ",")),
		fmt.Sprintf("Subject: %s", request.Subject),
		"",
		body,
	}, "\r\n")

	return smtp.SendMail(addr, auth, cfg.FromEmail, request.ToEmails, []byte(message))
}
```

- [ ] **Step 3: Run tests/build**

Run:

```bash
go test ./...
```

Expected: build succeeds.

---

## Task 11: Send Email Use Case

**Purpose:** Resolve active system config and send email through the provider strategy.

**Design pattern:** Use case service plus strategy. The email service orchestrates config lookup, provider execution, and result persistence.

**Files:**

- Create: `internal/email/repository.go`
- Create: `internal/email/postgres_repository.go`
- Create: `internal/email/service.go`
- Create: `internal/http/email_send_handler.go`
- Modify: `internal/bootstrap/router.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Define delivery attempt repository**

Create `internal/email/repository.go`:

```go
package email

import "context"

type Repository interface {
	CreateAttempt(ctx context.Context, attempt DeliveryAttempt) error
}
```

- [ ] **Step 2: Implement PostgreSQL attempt repository**

Create `internal/email/postgres_repository.go` with an insert into `email_delivery_attempts`.

- [ ] **Step 3: Define email service**

Create `internal/email/service.go`:

```go
package email

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/letien1912/email-service/internal/emailconfig"
	"github.com/letien1912/email-service/internal/provider"
)

type ConfigRepository interface {
	FindActiveSystem(ctx context.Context) (*emailconfig.EmailConfiguration, error)
	RecordFailure(ctx context.Context, id uuid.UUID, message string, threshold int) error
	RecordSuccess(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	configRepository ConfigRepository
	attemptRepository Repository
	sender provider.Sender
	failureThreshold int
}

func NewService(configRepository ConfigRepository, attemptRepository Repository, sender provider.Sender, failureThreshold int) *Service {
	return &Service{
		configRepository: configRepository,
		attemptRepository: attemptRepository,
		sender: sender,
		failureThreshold: failureThreshold,
	}
}

func (s *Service) Send(ctx context.Context, request SendRequest) error {
	cfg, err := s.configRepository.FindActiveSystem(ctx)
	if err != nil {
		return fmt.Errorf("find active system email config: %w", err)
	}
	if cfg == nil {
		return fmt.Errorf("no active system email configuration")
	}

	if err := s.sender.Send(ctx, *cfg, request); err != nil {
		_ = s.configRepository.RecordFailure(ctx, cfg.ID, err.Error(), s.failureThreshold)
		return fmt.Errorf("send email: %w", err)
	}

	return s.configRepository.RecordSuccess(ctx, cfg.ID)
}
```

- [ ] **Step 4: Add send handler**

Create request DTO:

```go
type SendEmailRequest struct {
	ToEmails []string `json:"to_emails" binding:"required,min=1,dive,email"`
	Subject  string   `json:"subject" binding:"required"`
	TextBody string   `json:"text_body"`
	HTMLBody string   `json:"html_body"`
}
```

Validate that at least one of `text_body` or `html_body` is present.

- [ ] **Step 5: Wire route**

Register:

```go
router.POST("/v1/emails/send", emailSendHandler.Send)
```

---

## Task 12: Delivery Attempt Logging And Failure Tracking

**Purpose:** Make failures visible and prevent repeated use of broken configs.

**Design pattern:** Status transition. Provider failures update configuration health through a controlled service/repository method.

**Files:**

- Modify: `internal/email/service.go`
- Modify: `internal/email/postgres_repository.go`
- Modify: `internal/emailconfig/postgres_repository.go`

- [ ] **Step 1: Log skipped send when no config exists**

When `FindActiveSystem` returns no config, create a delivery attempt:

```go
DeliveryAttempt{
	ID: uuid.New(),
	EmailConfigurationID: nil,
	ProviderType: nil,
	FromEmail: "",
	ToEmails: request.ToEmails,
	Subject: request.Subject,
	Status: DeliverySkippedNoConfig,
	ErrorMessage: pointer("no active system email configuration"),
}
```

- [ ] **Step 2: Log failed sends**

When provider send fails, insert a `failed` delivery attempt with the active config ID, provider type, recipients, subject, and error.

- [ ] **Step 3: Log successful sends**

When provider send succeeds, insert a `sent` delivery attempt.

- [ ] **Step 4: Implement failure threshold**

In `RecordFailure`, increment `failure_count`, set `last_error`, set `last_checked_at`, and change status to `unhealthy` when `failure_count + 1 >= threshold`.

- [ ] **Step 5: Reset failure state on success**

In `RecordSuccess`, set `failure_count = 0`, `last_error = NULL`, and `last_checked_at = now()`.

---

## Task 13: Integration Tests And Manual Run Guide

**Purpose:** Make the service repeatable for learning and future sessions.

**Design pattern:** Test pyramid. Unit tests cover rules, integration tests cover PostgreSQL behavior, manual testing covers real SMTP.

**Files:**

- Create: `README.md`
- Create tests near the packages they validate.

- [ ] **Step 1: Add unit tests**

Write tests for:

- Invalid SMTP ports are rejected.
- Send request requires recipients.
- Send request requires text or HTML body.
- Active config lookup skips disabled and unhealthy configs.

- [ ] **Step 2: Add repository integration tests**

Use real PostgreSQL manually at first. Test:

- Create system SMTP config.
- Enable config disables previous active config.
- Disabled config is not returned by `FindActiveSystem`.
- Unhealthy config is not returned by `FindActiveSystem`.

- [ ] **Step 3: Add README run guide**

Create `README.md` with:

```md
# Email Service

## Run PostgreSQL

Create a local database named `email_service`.

## Configure Environment

Set:

DATABASE_URL=postgres://postgres:postgres@localhost:5432/email_service?sslmode=disable
SERVER_PORT=8080
APP_ENV=development
SMTP_FAILURE_THRESHOLD=3

## Run Migrations

goose -dir migrations postgres "$DATABASE_URL" up

## Start Server

go run ./cmd/server

## Health Check

curl -s http://localhost:8080/healthz

## Create SMTP Config

curl -s -X POST http://localhost:8080/v1/admin/email-configs/smtp \
  -H 'Content-Type: application/json' \
  -d '{"name":"Local SMTP","from_email":"noreply@example.com","from_name":"Email Service","host":"localhost","port":1025,"username":"dev","password":"dev","use_tls":false,"start_tls":false}'
```

- [ ] **Step 4: Final verification**

Run:

```bash
go test ./...
go run ./cmd/server
```

Expected: tests pass and service starts.

---

## Notes For Learning Sessions

Before each task, explain:

- The Go concept being used.
- The library being introduced.
- The design pattern being practiced.
- Why the code belongs in that package.
- How to verify the task before moving on.

After each task, mark the task checkbox in this file.
