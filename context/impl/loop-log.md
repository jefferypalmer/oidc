---
created: "2026-04-24T00:00:00Z"
last_edited: "2026-04-24T00:00:00Z"
---
# Loop Log — oidc AuthRequest.Resource

Build site: context/plans/build-site.md
Branch: feat/authrequest-resource-rfc8707

### Iteration 1 — 2026-04-24
- O-001: AuthRequest.Resource field — DONE. Files: pkg/oidc/authorization.go. Build P, Tests N/A (field-only). Next: O-002
- O-002: CopyRequestObjectToAuthRequest resource copy — DONE. Files: pkg/op/auth_request.go. Build P, Tests N/A (lands with O-004). Next: O-003
- O-003: decoder test — DONE. Files: pkg/oidc/authorization_test.go. Build P, Tests P (TestAuthRequest_DecodeResource 3 subtests). Import: zitadel/schema (NOT gorilla/schema — matched existing precedent). Next: O-004
- O-004: CopyRequestObjectToAuthRequest test — DONE. Files: pkg/op/auth_request_test.go. Build P, Tests P (TestCopyRequestObjectToAuthRequest_Resource 2 subtests). Next: O-005
- O-005: full build + tests + R4 audit — DONE. `go build ./...` P. `go test ./...` P (all packages green, no regressions). R4 audit: all `oidc.AuthRequest{` call sites use named-field init → additive field safe. R5 example update skipped — recorded in impl-authrequest-resource.md. Next: (build complete — awaiting PR push)

Build site complete. 5/5 tasks DONE. Human action: push branch + open upstream PR.
