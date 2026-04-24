---
created: "2026-04-24T00:00:00Z"
last_edited: "2026-04-24T00:00:00Z"
---

# Build Site — oidc library AuthRequest.Resource

5 tasks across 3 tiers. Single kit: `cavekit-authrequest-resource.md`.

---

## Tier 0 — No Dependencies

| Task | Title | Cavekit | Requirement | Effort |
|------|-------|---------|-------------|--------|
| O-001 | Add `Resource []string `schema:"resource"`` field to `pkg/oidc/authorization.go` `AuthRequest` struct | cavekit-authrequest-resource.md | R1 | S |

## Tier 1 — Depends on Tier 0

| Task | Title | Cavekit | Requirement | blockedBy | Effort |
|------|-------|---------|-------------|-----------|--------|
| O-002 | Extend `CopyRequestObjectToAuthRequest` in `pkg/op/auth_request.go` to copy `Resource` from RequestObject | cavekit-authrequest-resource.md | R2 | O-001 | S |
| O-003 | Add decoder test in `pkg/oidc/authorization_test.go` (single + multiple `resource` values) | cavekit-authrequest-resource.md | R3 | O-001 | S |

## Tier 2 — Depends on Tier 1

| Task | Title | Cavekit | Requirement | blockedBy | Effort |
|------|-------|---------|-------------|-----------|--------|
| O-004 | Add `CopyRequestObjectToAuthRequest` test covering `Resource` copy in `pkg/op/auth_request_test.go` | cavekit-authrequest-resource.md | R3 | O-002 | S |
| O-005 | Full-repo build + test (`go build ./...` + `go test ./...`) + struct-literal audit (R4); draft upstream PR description | cavekit-authrequest-resource.md | R4, R5 | O-001, O-002, O-003, O-004 | S |

---

## Summary

| Tier | Tasks | Effort |
|------|-------|--------|
| 0    | 1     | S      |
| 1    | 2     | S,S    |
| 2    | 2     | S,S    |

**Total: 5 tasks, all Small.** Single-session completable.

## Coverage Matrix

| Cavekit | Req | Criterion | Task | Status |
|---|---|---|---|---|
| cavekit-authrequest-resource.md | R1 | `Resource []string `json:"resource" schema:"resource"`` added | O-001 | COVERED |
| cavekit-authrequest-resource.md | R1 | Field placement matches existing ordering | O-001 | COVERED |
| cavekit-authrequest-resource.md | R1 | `LogValue` NOT extended | O-001 | COVERED |
| cavekit-authrequest-resource.md | R1 | No other field renamed | O-001 | COVERED |
| cavekit-authrequest-resource.md | R2 | `CopyRequestObjectToAuthRequest` copies `Resource` when non-empty | O-002 | COVERED |
| cavekit-authrequest-resource.md | R2 | Position mirrors other slice copies | O-002 | COVERED |
| cavekit-authrequest-resource.md | R3 | Decoder test single `resource=...` | O-003 | COVERED |
| cavekit-authrequest-resource.md | R3 | Decoder test multiple `resource=...&resource=...` | O-003 | COVERED |
| cavekit-authrequest-resource.md | R3 | `CopyRequestObjectToAuthRequest` copy test | O-004 | COVERED |
| cavekit-authrequest-resource.md | R3 | `go test ./...` green | O-005 | COVERED |
| cavekit-authrequest-resource.md | R4 | No existing struct literal broken | O-005 | COVERED |
| cavekit-authrequest-resource.md | R4 | `go build ./...` green | O-005 | COVERED |
| cavekit-authrequest-resource.md | R5 | Example update (optional) — record skip | O-005 | COVERED |

## Cross-Repo Coordination

This build site produces an upstream PR against
`github.com/zitadel/oidc`. When the PR merges and Zitadel pulls the
bumped module, the sidecar path from
`../zitadel/context/kits/cavekit-rfc8707-resource.md` R7 becomes
skippable. Zitadel's T-012 (sidecar) can then be archived in favor of
direct `r.Data.Resource` reads in T-014.
