---
created: "2026-04-24T00:00:00Z"
last_edited: "2026-04-24T00:00:00Z"
---
# RFC 8707 — Resource Indicators for OAuth 2.0 (excerpt)

Authoritative source: https://www.rfc-editor.org/rfc/rfc8707.html

## §2 — Request Parameter

> The client sends the URI of the resource where the requested access
> token will be used as a parameter `resource` when making
> authorization requests as defined in Section 4.1.1 of [RFC6749]
> (authorization code grant) and token requests as defined in
> Section 4.3.2, Section 4.4.2, Section 4.5, and Section 6 of
> [RFC6749] or any other grant type.

Key properties enforced in the library:
- Parameter name: `resource`.
- May appear more than once. Each value is a distinct resource URI.
  Therefore `Resource []string` (not `SpaceDelimitedArray`).
- Every value MUST be an absolute URI without fragment.
- The authorization server MAY reject the request with
  `invalid_target` (RFC 8707 §2) when it cannot or will not issue
  a token for the requested resource.

## Library impact

- `AuthRequest` (currently no `Resource`): needs `Resource []string `schema:"resource"``.
- `TokenExchangeRequest.Resource []string `schema:"resource"`` — **already present**
  (pkg/oidc/token_request.go:234).
- `RequestObject` (embeds `AuthRequest`): inherits `Resource` automatically.
- `CopyRequestObjectToAuthRequest`: must copy the new field (pkg/op/auth_request.go).
