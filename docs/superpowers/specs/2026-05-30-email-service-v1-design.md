# Email Service V1 Design

## Goal

Build the first runnable version of a centralized email delivery service in Go. Version 1 focuses on a system-level SMTP configuration, HTTP endpoints for managing that configuration, and a working email send flow. Multi-tenant fallback and Microsoft Graph support are planned as later increments, but the design keeps room for them from the start.

The project should also be used as a practical Go learning path. Each implementation step should explain the Go concepts, libraries, and design patterns being introduced before they are added to the codebase.

## Scope

V1 includes:

- HTTP service with JSON APIs.
- Development-only admin endpoints without authentication.
- System-level email configuration management.
- SMTP provider support.
- PostgreSQL persistence.
- Email configuration health/status tracking.
- Delivery attempt logging.
- Readiness and liveness endpoints.

V1 does not include:

- Organization or enterprise tenant resolution.
- Microsoft Graph sending implementation.
- Full authentication or RBAC.
- Attachments, templates, queues, retries, or background workers.

## Architecture

Use a layered single Go service. This keeps the first version runnable while preserving clear boundaries for future growth.

Main parts:

- `cmd/server`: service entrypoint.
- `internal/config`: environment and application configuration.
- `internal/bootstrap`: startup wiring for config, logger, database, router, and HTTP server.
- `internal/http`: route registration, handlers, request DTOs, and response DTOs.
- `internal/emailconfig`: email configuration domain logic and persistence.
- `internal/email`: send request handling, config resolution, delivery attempt tracking.
- `internal/provider`: provider interface and SMTP implementation.
- `migrations`: PostgreSQL schema migrations.

The send flow should depend on a provider interface, not directly on SMTP. That allows Microsoft Graph to be added later without rewriting the HTTP send endpoint or delivery workflow.

## Design Patterns To Practice

Use design patterns where they solve real project problems and keep the code understandable:

- Repository pattern: isolate PostgreSQL queries behind interfaces such as email configuration repositories and delivery attempt repositories.
- Service layer pattern: keep business rules, such as enable/disable behavior and send decisions, outside HTTP handlers.
- Strategy pattern: choose the correct email provider implementation through a common provider interface.
- Factory pattern: create provider implementations from persisted configuration records.
- Dependency injection: wire repositories, services, and providers at startup instead of constructing them inside handlers.
- Unit of work or transaction boundary: enable one configuration and disable competing configurations atomically.

Avoid adding patterns only for decoration. Each pattern should be introduced when the code reaches the problem that pattern solves.

## Tenant Model

The final product must support this fallback order:

1. Organization-level enabled healthy configuration.
2. Enterprise-level enabled healthy configuration.
3. System-level enabled healthy configuration.

V1 implements only the system level. The database still includes tenant-scope fields so later work can add enterprise and organization resolution without a schema rewrite.

Tenant scope rules:

- `scope_type = 'system'`: `enterprise_id` and `organization_id` are both `NULL`.
- `scope_type = 'enterprise'`: `enterprise_id` is set and `organization_id` is `NULL`.
- `scope_type = 'organization'`: both `enterprise_id` and `organization_id` are set.

## Provider Model

Each email configuration can use exactly one provider type at a time:

- SMTP.
- Microsoft Graph.

The schema must not store SMTP and Graph details together in the same config row. Use one shared metadata table and one provider-specific detail table per provider.

V1 implements SMTP only. Graph tables can exist in the schema if useful, but no Graph sending endpoint or Graph provider adapter is required for V1.

## PostgreSQL Schema

Shared metadata table:

```sql
email_configurations
```

Fields:

- `id uuid primary key`
- `scope_type text not null`
- `enterprise_id uuid null`
- `organization_id uuid null`
- `provider_type text not null`
- `name text not null`
- `from_email text not null`
- `from_name text not null`
- `enabled boolean not null default false`
- `status text not null`
- `failure_count integer not null default 0`
- `last_error text null`
- `last_checked_at timestamptz null`
- `created_at timestamptz not null`
- `updated_at timestamptz not null`

SMTP detail table:

```sql
smtp_configurations
```

Fields:

- `email_configuration_id uuid primary key references email_configurations(id) on delete cascade`
- `host text not null`
- `port integer not null`
- `username text not null`
- `password_encrypted text not null`
- `use_tls boolean not null`
- `start_tls boolean not null`

Graph detail table for later:

```sql
graph_configurations
```

Fields:

- `email_configuration_id uuid primary key references email_configurations(id) on delete cascade`
- `tenant_id text not null`
- `client_id text not null`
- `client_secret_encrypted text not null`
- `sender_user_id text not null`

Required constraints:

- `scope_type` is one of `system`, `enterprise`, `organization`.
- `provider_type` is one of `smtp`, `graph`.
- `status` is one of `active`, `unhealthy`, `disabled`.
- System configs must not have `enterprise_id` or `organization_id`.
- Enterprise configs must have `enterprise_id` and must not have `organization_id`.
- Organization configs must have both `enterprise_id` and `organization_id`.
- Only one enabled configuration can exist per tenant scope.
- SMTP ports must be between `1` and `65535`.
- A config marked `enabled = true` should not have `status = 'disabled'`.

Provider exclusivity:

- An SMTP config must have exactly one row in `smtp_configurations`.
- A Graph config must have exactly one row in `graph_configurations`.
- A config must never have both SMTP and Graph detail rows.

Some provider exclusivity checks may require application-level validation or database triggers because cross-table constraints cannot be expressed with a simple PostgreSQL `CHECK` constraint.

## Status Management

Each configuration has a status:

- `active`: eligible for sending.
- `unhealthy`: skipped by send resolution because recent provider errors indicate it is not safe to use.
- `disabled`: manually disabled and skipped.

The send flow should only use a configuration when:

- `enabled = true`.
- `status = 'active'`.

On provider failure, V1 should record the delivery attempt and increment `failure_count`. Once failure handling is implemented more fully, repeated authentication, connection, or provider errors should move the configuration to `unhealthy`.

V1 can start with a simple threshold such as `3` consecutive failures. Revalidation and manual repair can be added later.

## Delivery Attempts

Store delivery attempts for observability and debugging:

```sql
email_delivery_attempts
```

Fields:

- `id uuid primary key`
- `email_configuration_id uuid null references email_configurations(id)`
- `provider_type text null`
- `from_email text not null`
- `to_emails text[] not null`
- `subject text not null`
- `status text not null`
- `error_message text null`
- `created_at timestamptz not null`

Statuses:

- `sent`
- `failed`
- `skipped_no_config`

## HTTP API

V1 endpoints:

- `GET /healthz`: liveness check.
- `GET /readyz`: readiness check, including database connectivity.
- `POST /v1/admin/email-configs/smtp`: create a system SMTP config.
- `GET /v1/admin/email-configs`: list email configs.
- `POST /v1/admin/email-configs/{id}/enable`: enable one config and disable any other enabled config in the same scope.
- `POST /v1/admin/email-configs/{id}/disable`: disable a config.
- `POST /v1/emails/send`: send an email using the active healthy system config.

Admin endpoints are development-only in V1. Production authentication is intentionally deferred.

## API Response Shape

Use a consistent JSON response envelope:

```json
{
  "success": true,
  "data": {},
  "error": null
}
```

For failures:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "validation_error",
    "message": "from_email is required"
  }
}
```

## Library Choices

Use these libraries in V1:

- `github.com/gin-gonic/gin`: HTTP routing, JSON binding, middleware, and endpoint grouping.
- `github.com/jackc/pgx/v5`: PostgreSQL driver and connection pool.
- `github.com/pressly/goose/v3`: database migrations stored in `migrations/`.
- `github.com/google/uuid`: UUID generation and parsing.
- `github.com/go-playground/validator/v10`: request validation, mostly through Gin binding tags.
- `github.com/stretchr/testify`: readable test assertions.
- `github.com/testcontainers/testcontainers-go`: later integration tests against real PostgreSQL in Docker.
- `github.com/spf13/viper`: existing config loading from `.env` and environment variables.

Use the standard library for:

- `log/slog`: structured logging.
- `net/smtp`: first runnable SMTP implementation.
- `context`, `time`, and other core service primitives.

Each library should be explained before it is added or used in implementation.

## Implementation Strategy

Build in small runnable increments:

1. Improve configuration loading and startup wiring.
2. Add HTTP server with health endpoints.
3. Add PostgreSQL connection pool.
4. Add migrations for email config and delivery attempt tables.
5. Add config create/list/enable/disable endpoints.
6. Add SMTP provider interface and implementation.
7. Add send endpoint using the active healthy system config.
8. Add delivery attempt logging and basic failure status handling.
9. Add focused unit and integration tests.

## Testing Strategy

Use TDD for implementation tasks:

- Unit tests for config resolution, status decisions, validation, and provider selection.
- Handler tests for request validation and response shape.
- Repository tests with PostgreSQL for constraints and enable/disable behavior.
- Provider tests with a fake provider first, then SMTP behavior can be manually tested against a local or sandbox SMTP server.

The first working version should prioritize correctness of tenant/provider rules and database constraints over breadth of features.

## Open Follow-Up Work

After V1 is runnable:

- Add enterprise and organization tables.
- Implement resolver fallback from organization to enterprise to system.
- Add Microsoft Graph provider implementation.
- Add secret encryption or external secret manager.
- Add admin authentication.
- Add queues and background retries.
- Add templates and attachments.
- Add observability metrics.
