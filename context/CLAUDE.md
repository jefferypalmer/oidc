# Context Hierarchy — github.com/zitadel/oidc

Cross-repo-linked: this context was bootstrapped in service of
`../zitadel/context/` for the DCR feature (specifically
`cavekit-rfc8707-resource.md` R7, which needs `AuthRequest.Resource`
to drop its sidecar).

## Tiers
- refs/   — Source material (what IS). Read-only.
- kits/   — Requirements (what MUST BE). Start at cavekit-overview.md.
- plans/  — Task graph (HOW). Start at build-site.md.
- impl/   — Progress tracking (what WAS DONE).

## Scope
This context tracks ONLY changes needed to support Zitadel's DCR
Tier-3 RFC 8707 implementation. It is NOT a full-codebase adoption of
Cavekit in the oidc library.
