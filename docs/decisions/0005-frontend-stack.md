# ADR 0005 — React, TypeScript, Vite, and Tailwind dashboard

- Status: Accepted
- Phase: 0

## Context

The web panel must be modern, responsive, accessible, and maintainable with reusable components.

## Options considered

1. React + TypeScript + Vite + Tailwind CSS.
2. Vue + TypeScript + Vite.
3. Server-rendered Go templates.
4. Plain HTML/JavaScript.

## Decision

Use React, TypeScript, Vite, and Tailwind CSS for the dashboard.

Build a consistent design system with reusable components rather than a generic admin template.

## Consequences

- Strong frontend tooling and component ecosystem.
- Requires a Node.js toolchain for development/build.
- Must enforce accessibility and responsive behavior in tests/review.
- No fake production statistics are allowed.

## Validation

Phase 1 pins versions and establishes linting/build. Phase 6 verifies main dashboard flows against a real API.
