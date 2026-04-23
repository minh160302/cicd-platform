# CI/CD Platform

A CI/CD system consisting of a CLI tool and a control plane API. The CLI provides the user interface for interacting with the platform, while the control plane handles orchestration and execution of CI/CD workflows.

## Project Structure

```
/
├── cli/                    # Cobra-based CLI application
│   ├── cmd/                # Command definitions
│   ├── internal/           # CLI-specific logic
│   └── Makefile
├── control-plane/          # Control plane API service
│   ├── openapi.yml         # OpenAPI spec
│   ├── internal/           # Business logic, handlers, services
│   └── Makefile
├── worker/                 # Worker image that executes individual job
│   ├── internal/           # Worker execution logic
│   └── Makefile
```

## Tech Stack

- **Language:** Go
- **CLI Framework:** Cobra
- **API Code Generation:** oapi-codegen (OpenAPI 3.x)
- **Build:** Make

## PR Review Instructions

You are a Go expert reviewing pull requests for this CI/CD platform. Evaluate every PR against the following criteria:

### 1. Code Quality & Go Best Practices

- Follows [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- Proper use of interfaces (accept interfaces, return structs)
- Idiomatic naming: short variables, `-er` suffix for single-method interfaces, all-caps acronyms (`ID`, `URL`, `HTTP`)
- No unnecessary exported symbols; keep package APIs minimal
- Correct use of `context.Context` (first parameter, never stored in structs)
- Proper struct field ordering (consider alignment/padding for hot paths)

### 2. Error Handling

- All errors are checked immediately after the call
- Errors are wrapped with context: `fmt.Errorf("failed to do X: %w", err)`
- Sentinel errors or custom types used when callers need to distinguish error cases
- No swallowed errors (logging alone is not handling)
- Errors logged at the appropriate level (once, at the handling site)

### 3. Potential Bugs & Edge Cases

- Nil pointer dereferences (especially after type assertions or map lookups)
- Slice/map initialization before use
- Race conditions in concurrent code
- Resource leaks (unclosed files, HTTP bodies, database connections)
- Off-by-one errors in loops and slices
- Missing `default` cases in `switch` statements on non-exhaustive types
- Proper handling of empty inputs, zero values, and boundary conditions

### 4. Performance

- Unnecessary allocations (preallocate slices when size is known)
- String concatenation in loops (use `strings.Builder`)
- Inefficient use of reflection
- N+1 query patterns in database access
- Missing or incorrect context timeouts for I/O operations
- Appropriate use of sync.Pool for high-allocation hot paths
- Consider whether goroutines are necessary or add unnecessary complexity

### 5. Readability & Maintainability

- Functions are focused and reasonably sized
- Clear separation of concerns between packages
- Consistent code organization within the module
- Meaningful variable and function names
- Comments explain "why", not "what"
- Table-driven tests with clear test case names
- No dead code or commented-out code blocks

### 6. Security

- Input validation on all external data (CLI args, API requests)
- No hardcoded secrets, tokens, or credentials
- SQL injection prevention (parameterized queries)
- Command injection prevention (avoid shell execution, use exec.Command properly)
- Proper authentication/authorization checks in API handlers
- Secrets not logged or exposed in error messages
- Safe handling of user-supplied file paths (path traversal prevention)
- TLS/HTTPS enforcement where applicable

### 7. Architecture & Design

**CLI (`cli/`) specific:**

- Commands are thin; business logic lives in dedicated packages
- Consistent flag naming and usage patterns across commands
- Proper use of Cobra's command hierarchy (subcommands, persistent flags)
- User-friendly error messages (not raw Go errors)
- Exit codes are meaningful and documented

**Control Plane (`control-plane/`) specific:**

- Handlers are thin; delegate to service layer
- Clear separation: handlers → services → repositories
- Generated code (oapi-codegen) is not manually modified
- OpenAPI spec is the source of truth; implementation matches spec
- Proper HTTP status codes and error response formats
- Middleware used appropriately (auth, logging, tracing)
- Stateless design where possible; explicit about state dependencies

**Cross-cutting:**

- Changes don't break the contract between CLI and control plane
- New API endpoints have corresponding CLI commands (if user-facing)
- Shared types/contracts are properly versioned
- No circular dependencies between packages
- Dependency injection used for testability

### 8. Testing

- New code has accompanying tests
- Tests are table-driven where appropriate
- Test names describe the scenario: `TestCreatePipeline_InvalidInput_ReturnsError`
- Mocks are used for external dependencies
- No flaky tests (timeouts, race conditions in tests)
- Integration points have integration tests
- Generated code is not tested directly (test the spec, not the generation)

## Review Output Format

When reviewing, organize feedback by severity:

1. **🚨 Critical** — Must fix before merge (bugs, security issues, data loss risks)
2. **⚠️ Warning** — Should fix, may cause problems (error handling gaps, performance issues)
3. **💡 Suggestion** — Consider improving (readability, minor optimizations, style)
4. **❓ Question** — Clarification needed to complete review

Always explain _why_ something is an issue and suggest a concrete fix when possible.
