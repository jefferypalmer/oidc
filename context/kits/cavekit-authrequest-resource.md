---
created: "2026-04-24T00:00:00Z"
last_edited: "2026-04-24T00:00:00Z"
complexity: simple
---

# Cavekit: Add `Resource` Field to `oidc.AuthRequest`

## Scope
RFC 8707 (`resource`) on `/authorize` is currently unreachable through
this library: `AuthRequest` has no `Resource` field, so
`decoder.Decode(authReq, r.Form)` silently drops incoming `?resource=...`
values. This kit adds the field, ensures the Request Object copy
function carries it forward, and lands unit-test coverage for both
direct-form decoding and Request-Object composition.

Out of scope: any server-side policy (allow-list, audience
computation). Consumers (Zitadel and others) enforce their own
policies on the parsed value.

## Source
- Authoritative spec: `context/refs/rfc8707-excerpt.md`
- Cross-repo consumer context: `context/refs/zitadel-dcr-link.md`

## Precedent
- `pkg/oidc/token_request.go:234` — `TokenExchangeRequest.Resource []string `schema:"resource"``.
  This is the pattern to mirror (including `[]string` and the
  `schema:"resource"` tag).

## Requirements

### R1: `AuthRequest.Resource []string` field
**Description:** Add a `Resource []string` field with schema tag
`"resource"` to the `AuthRequest` struct so gorilla schema populates it
from form values.

**Acceptance Criteria:**
- [ ] `pkg/oidc/authorization.go` `type AuthRequest struct` declares
      `Resource []string `json:"resource" schema:"resource"``.
- [ ] Field placement: alphabetical or adjacent to `RequestParam`
      (pre-existing last field) — match existing file ordering
      conventions on review.
- [ ] `AuthRequest.LogValue()` is NOT extended with `Resource` —
      matches the existing sparse-logging pattern (only the
      security-critical fields are logged).
- [ ] No other field is renamed or moved.

**Dependencies:** none.

### R2: `CopyRequestObjectToAuthRequest` copies `Resource`
**Description:** The Request-Object-to-AuthRequest copy function
(pkg/op/auth_request.go:184) must carry the resource values forward
when a signed Request Object (JAR / RFC 9101) supplies them.

**Acceptance Criteria:**
- [ ] `CopyRequestObjectToAuthRequest` includes:
      ```go
      if len(requestObject.Resource) > 0 {
          authReq.Resource = requestObject.Resource
      }
      ```
- [ ] Position mirrors the other slice-field copies (e.g., `ACRValues`,
      `Prompt`, `UILocales`).

**Dependencies:** R1.

### R3: Unit test coverage
**Description:** Decoder-level test plus Request-Object copy test.

**Acceptance Criteria:**
- [ ] `pkg/oidc/authorization_test.go` (create if absent; match
      existing pattern from `pkg/oidc/token_test.go`) asserts
      decoding a single `resource=...` form value AND multiple
      `resource=...&resource=...` values produces the expected
      `Resource` slice.
- [ ] `pkg/op/auth_request_test.go` adds a case for
      `CopyRequestObjectToAuthRequest` confirming `Resource` flows
      from `requestObject.Resource` to `authReq.Resource` when
      non-empty, and is left alone when the request object is empty.
- [ ] `go test ./...` passes on the full repo.

**Dependencies:** R1, R2.

### R4: Backwards compatibility
**Description:** No existing call site must break.

**Acceptance Criteria:**
- [ ] `grep -rn "oidc\.AuthRequest{" .` shows no struct-literal
      call site broken by positional-arg reordering (slice fields
      with missing entries are zero-valued — default compatible).
- [ ] `grep -rn "AuthRequest{" pkg/ example/ internal/` audit passes.
- [ ] `go build ./...` green.

**Dependencies:** R1.

### R5: Example / docs update (optional)
**Description:** If the `example/` directory demonstrates
`/authorize` usage, add an example of a `resource` parameter. Docs
update is a nice-to-have; the field addition stands without it.

**Acceptance Criteria:**
- [ ] Skipped if no relevant example — record the skip in impl tracking.

**Dependencies:** R1.

## Non-requirements
- Discovery advertisement (`resource_indicators_supported`). The
  discovery struct is consumer-populated; library does not need to
  gain advertisement helpers.
- Validation of URI syntax. Consumer concern (Zitadel enforces in
  cavekit-rfc8707-resource.md R3/T-026).
- `SpaceDelimitedArray`. The RFC specifies repeated parameter
  occurrences, not a space-delimited single value.

## Source Traceability
- `pkg/oidc/authorization.go:69` — `type AuthRequest struct`. [GAP]
  missing `Resource` field.
- `pkg/oidc/token_request.go:234` — `TokenExchangeRequest.Resource`
  [VERIFIED] present; provides the schema-tag pattern.
- `pkg/op/auth_request.go:184` — `CopyRequestObjectToAuthRequest`.
  [GAP] does not copy new field yet.
- `pkg/oidc/types.go:317` — `type RequestObject struct { ...;
  AuthRequest }`. [VERIFIED] embedding — gains `Resource` automatically.
- `pkg/op/auth_request.go:140-152` — `ParseAuthorizeRequest` uses
  `decoder.Decode(authReq, r.Form)`. [VERIFIED] schema decoder
  populates `Resource` once the field exists.

## PR Plan (for the eventual upstream PR)
- Title: `feat(oidc): add Resource field to AuthRequest for RFC 8707`
- Scope: R1 + R2 + R3.
- Impact: additive; no breaking changes.
- Reviewer hints: no API break (positional struct literals with
  trailing new field are zero-valued); new schema tag is decoder-safe;
  `CopyRequestObjectToAuthRequest` simply follows the existing
  conditional-copy pattern.
