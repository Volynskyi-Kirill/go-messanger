# Code Review Guidelines

When reviewing code, follow these principles:

## Error Handling
- Verify that all possible errors are properly handled, including:
  - JSON parsing errors
  - Database operations
  - Network requests
  - File I/O operations
  - Type conversions and assertions
- Ensure error messages are descriptive and actionable

## Naming Conventions
- Check that all function and variable names are logical and meaningful
- Verify there are no grammatical errors in identifiers
- Ensure consistent language usage (prefer English for all identifiers)
- Names should clearly convey purpose and intent

## Function Design
- Verify functions are atomic (do one thing well)
- Check for idempotency where appropriate
- Functions should have clear, single responsibilities
- Side effects should be minimized and documented

## Magic Values and Constants
- No hardcoded values should be passed directly as strings
- Extract all magic values (ports, URLs, timeouts, etc.) to constants or configuration
- Port numbers like "8080" should be defined as constants or read from config
- All configurable values should be externalized

## Error Management
- Error messages should not be duplicated across the codebase
- Define errors as variables and reuse them consistently
- Use custom error types for domain-specific errors
- Example: `var ErrUserNotFound = errors.New("user not found")`

## Fatal Error Handling
- If the program cannot or should not continue after a fatal error, ensure proper program exit
- Use appropriate exit codes for different error scenarios
- Clean up resources before termination

## DRY Principle (Don't Repeat Yourself)
- Check that error handling logic is not duplicated in multiple places
- Look for repeated code patterns and suggest abstractions
- Ensure validation logic is centralized
- Common operations should be extracted into utility functions
- Database transaction handling should follow consistent patterns
