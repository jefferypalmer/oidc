---
created: "2026-04-24T00:00:00Z"
last_edited: "2026-04-24T00:00:00Z"
---
# Implementation Tracking: AuthRequest.Resource

Build site: context/plans/build-site.md
Branch: feat/authrequest-resource-rfc8707

| Task | Status | Notes |
|------|--------|-------|
| O-001 | DONE | Added `Resource []string `json:"resource,omitempty" schema:"resource"`` after `CodeChallengeMethod` and before `RequestParam` in `pkg/oidc/authorization.go` (mirrors `TokenExchangeRequest.Resource` pattern at `pkg/oidc/token_request.go:234`). `LogValue` left alone (matches existing sparse-logging convention). No other field renamed. |
| O-002 | DONE | Added conditional copy in `pkg/op/auth_request.go` `CopyRequestObjectToAuthRequest`, placed between `CodeChallengeMethod` copy and `authReq.RequestParam = ""` reset — mirrors the `len(slice) > 0` pattern used for `ACRValues`, `Prompt`, `UILocales`. |
| O-003 | DONE | Added `TestAuthRequest_DecodeResource` in `pkg/oidc/authorization_test.go` covering absent / single / multiple `resource` form values. Uses `github.com/zitadel/schema` (same import as the existing `pkg/oidc/types_test.go` precedent, NOT `gorilla/schema`). `go test ./pkg/oidc/` green. |
| O-004 | DONE | Added `TestCopyRequestObjectToAuthRequest_Resource` in `pkg/op/auth_request_test.go` covering (a) copy-when-non-empty and (b) leave-existing-when-reqobj-empty. `go test ./pkg/op/` green. |
| O-005 | DONE | `go build ./...` and `go test ./...` both green on branch `feat/authrequest-resource-rfc8707`. No struct-literal audit regressions — all `oidc.AuthRequest{` call sites use named-field initialization (grep across `pkg/` + `example/`), so additive field introduction is backward compatible. Example update (R5 optional) skipped — the `example/` programs do not demonstrate RFC 8707 and the library change is spec-documentary on its own. |

## Upstream PR plan

- Branch: `feat/authrequest-resource-rfc8707` (local).
- Title: `feat(oidc): add Resource field to AuthRequest for RFC 8707`
- Summary: adds `AuthRequest.Resource []string` so `/authorize` consumers can parse RFC 8707 resource indicators; extends `CopyRequestObjectToAuthRequest` to carry the value from signed Request Objects; ships decoder + copy tests.
- Human action required: pushing the branch and opening the PR against `github.com/zitadel/oidc` — this session's agent does not have credentials to push to the upstream remote.

## Cross-repo

- Once the PR merges and Zitadel bumps `github.com/zitadel/oidc/v3` past the merge SHA, Zitadel's T-012 sidecar in `../zitadel/context/plans/build-site.md` becomes skippable and T-014 can read `r.Data.Resource` directly. Archive the sidecar implementation from T-012 when that bump lands.
