# ADR 0001 — Project identity and naming

- Status: Accepted
- Phase: 0

## Context

The local repository/folder is named `discordbothostingplatform`, but the requested GitHub repository name is `tigeros`. The project vision is broader than Discord bots: it is a generic self-hosted application hosting platform with Discord bot hosting as the first use case.

## Options considered

1. Name the project around Discord bot hosting.
2. Name the project TigerOS and treat Discord as a template/workload.
3. Keep separate products for bots and generic hosting.

## Decision

Use **TigerOS** as the project name in documentation and public identity. The GitHub repository is `Tiiker1/tigeros`.

The local folder and early Git history may retain the old name. Documentation must explain this mismatch.

Discord bot hosting is a first-class template and onboarding flow, not the architectural scope.

## Consequences

- Generic application concepts remain central.
- Users are not misled about product capabilities.
- Historical folder name requires a note in documentation.
- Future rename of the local folder is optional and non-functional.

## Validation

Documentation review confirms README, architecture, roadmap, and security docs consistently describe TigerOS as a generic platform.
