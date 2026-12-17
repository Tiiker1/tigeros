# ADR 0012 — Dashboard toolchain

- Status: Accepted
- Phase: 1

## Context

The dashboard needs a modern, reproducible frontend toolchain that satisfies the project stack decision without adding unnecessary dependencies.

## Options considered

1. React 19 + Vite 8 + TypeScript 6 + Tailwind 4.
2. React 19 + Vite 8 + TypeScript 7.
3. Tailwind 3 with PostCSS configuration.
4. No linting/formatting tooling in Phase 1.

## Decision

Pin exact versions in `web/dashboard/package.json`:

- React 19.3.1
- React DOM 19.3.1
- Vite 8.4.4
- `@vitejs/plugin-react` 6.3.1
- TypeScript 6.0.3
- Tailwind CSS 4.3.5 with `@tailwindcss/vite` 4.3.5
- ESLint 10.17.0
- `typescript-eslint` 8.76.0
- Prettier 3.10.3

Pin Node.js 26.14.0 in `.nvmrc`.

TypeScript 6.0.3 is used instead of 7.0.2 because `typescript-eslint` 8.76.0 declares support for TypeScript `<6.1.0`.

Vite proxies `/api` to the Go API at `http://127.0.0.1:8080` during development.

The Phase 1 dashboard displays real API health and no fake statistics.

## Consequences

- `npm ci` is reproducible from the committed lockfile.
- CI can lint, format-check, and build the dashboard.
- No frontend test framework is added in Phase 1; initial unit tests are Go tests.
- Tailwind 4 uses the Vite plugin instead of a PostCSS config.

## Validation

`npm ci`, `npm run lint`, `npm run format:check`, and `npm run build` passed locally on 2026-12-17.
