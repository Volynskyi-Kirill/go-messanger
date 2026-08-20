---
name: review
description: >-
    Use this skill to perform a code review on recent commits using the project's guidelines.
    Accepts an argument for the number of commits to review (defaults to the latest commit),
    and optionally a description of the task that was completed for context.
---

# Code Review Skill

This skill performs a code review on recent commits using the project's specific guidelines.

## Instructions

1. Determine the number of commits to review and any provided task description. The user may specify these (e.g., "review the last 3 commits for the task 'add user authentication'"). If no number is specified, default to reviewing the last 1 commit.
2. If a task description was provided, use it to understand the context and goals of the changes. Check if the code adequately implements the requested task.
3. Fetch the code changes for the specified commits (for example, using `git diff HEAD~<N> HEAD` or `git log -p -n <N>`).
4. Review the changes against the project's specific guidelines below:

### Error Handling

- Verify that all possible errors are properly handled, including JSON parsing, database operations, network requests, file I/O, and type conversions/assertions.
- Ensure error messages are descriptive and actionable.

### Naming Conventions

- Check that all function and variable names are logical and meaningful.
- Verify there are no grammatical errors in identifiers.
- Ensure consistent language usage (prefer English for all identifiers).
- Names should clearly convey purpose and intent.

### Function Design

- Verify functions are atomic (do one thing well).
- Check for idempotency where appropriate.
- Functions should have clear, single responsibilities.
- Side effects should be minimized and documented.

### Magic Values and Constants

- No hardcoded values should be passed directly as strings.
- Extract all magic values (ports, URLs, timeouts, etc.) to constants or configuration.
- Port numbers like "8080" should be defined as constants or read from config.
- All configurable values should be externalized.

### Error Management

- Error messages should not be duplicated across the codebase.
- Define errors as variables and reuse them consistently (Example: `var ErrUserNotFound = errors.New("user not found")`).
- Use custom error types for domain-specific errors.

### Fatal Error Handling

- If the program cannot or should not continue after a fatal error, ensure proper program exit.
- Use appropriate exit codes for different error scenarios.
- Clean up resources before termination.

### DRY Principle (Don't Repeat Yourself)

- Check that error handling logic is not duplicated in multiple places.
- Look for repeated code patterns and suggest abstractions.
- Ensure validation logic is centralized.
- Common operations should be extracted into utility functions.
- Database transaction handling should follow consistent patterns.

4. Present a structured feedback report to the user summarizing any violations, suggestions for improvement, and highlighting good practices.
