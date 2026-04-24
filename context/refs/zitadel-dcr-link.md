---
created: "2026-04-24T00:00:00Z"
last_edited: "2026-04-24T00:00:00Z"
---
# Cross-Repo Reference — Zitadel DCR

This oidc-library work exists to unblock Zitadel's Dynamic Client
Registration (DCR) feature.

## Upstream consumer

- Repo: `../zitadel` (checkout at `/home/jeff/zitadel`).
- Build site: `../zitadel/context/plans/build-site.md`.
- Relevant tasks:
  - **T-005** (already decided 2026-04-24): upstream lib pinned at
    `v3.47.5` has no `AuthRequest.Resource` → select sidecar path (b).
  - **T-012** (Tier 1): sidecar wrapper + context-scoped resource map.
  - **T-013** (Tier 1): open upstream PR adding `AuthRequest.Resource`.
    **Previously flagged human-owned; now agent-owned** since the
    library tree is directly editable at `../oidc`.
  - **T-014** (Tier 1): `auth_request_converter.go` populates
    `domain.AuthRequest.Resources`. If T-013 merges and Zitadel pulls
    the bump before Tier 1 lands, the sidecar path is skippable.

## Why this repo has a limited cavekit

Only one feature is in scope here (`AuthRequest.Resource`). The kit
set is intentionally small — one kit, one build site, one impl
tracking file. No overview.md, no designs/, no full bootstrap.

## Cross-repo coordination

- Zitadel-side impl tracking that references this repo:
  `../zitadel/context/impl/m5-authrequest-resource-decision-t005.md`.
- Zitadel-side codex review finding that this repo's change can unblock:
  `../zitadel/context/impl/impl-review-findings.md` F-001.
