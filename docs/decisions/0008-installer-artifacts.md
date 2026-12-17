# ADR 0008 — Shared installer artifacts

- Status: Accepted
- Phase: 0

## Context

The platform supports both an existing-Linux installer and a bootable ISO. Maintaining independent implementations would cause drift.

## Options considered

1. Separate installer codebases and package lists.
2. Shared release artifacts consumed by both installers.
3. ISO only, with manual existing-server install.

## Decision

The ISO and existing-Linux installer consume the same versioned platform release artifacts.

Both installers may have OS-specific detection and bootloader/disk setup, but package contents, service configuration, and platform setup logic must come from the shared release pipeline.

## Consequences

- Requires a release artifact pipeline early enough to support installers.
- Installer configuration must be parameterized by environment.
- Reduces divergence and test burden long term.

## Validation

Phase 9/10 tests must compare installed services and versions from both methods.
