# AGENTS.md

## Repository expectations

- Use Go with the standard library first; prefer `net/http` unless a framework is clearly justified.
- Structure code with clear package boundaries such as `cmd/`, `internal/handlers`, `internal/service`, `internal/repository`, `internal/client`, and `internal/domain`.
- Keep HTTP handlers thin; place business rules in services.
- Propagate `context.Context` through handlers, services, repositories, and outbound clients.
- Use constructor injection for dependencies.
- Return explicit errors and wrap them with contextual information where useful.
- Prefer interfaces at boundaries, not everywhere.
- Use table-driven tests for service and handler behavior.
- Add comments only where logic is non-obvious.
- When suggesting patterns, explain why the pattern is justified and what trade-off it introduces.
- For interview-style tasks, prioritize readability, correctness, and pragmatic delivery over overengineering.

## Go backend defaults

- Validate input at the transport boundary.
- Separate request/response DTOs from domain models when useful.
- Use middleware for logging, panic recovery, authentication, and request tracing.
- Prefer composition over inheritance-like abstractions.
- Keep functions small and focused.