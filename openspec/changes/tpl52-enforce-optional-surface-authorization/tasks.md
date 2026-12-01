# Tasks

## 1. Implement and verify

- [x] 1.1 Map advertised and registered optional MCP and REST endpoints to their scopes, methods, resource rules and effective configuration.
- [x] 1.2 Reuse the per-operation authorization and decision audit before optional handlers are invoked. Preserve disabled exposure and default behavior.
- [x] 1.3 Run real registered-handler tests for allowed and denied calls, disabled exposure, redaction and observable side effects. Record transport, profile and revisions.
- [ ] 1.4 Record bounded authorization denials for absent or malformed REST authority without copying header or credential values; retain the existing 401 response and no-effect behavior.
- [ ] 1.5 Verify default-profile discovery omits conditional tools and setter-installed webhook storage does not silently expand the constructor's transport registry; retain the existing feature flags and registration order.

## 2. Review and archive

- [ ] 2.1 Independently review the acceptance evidence for scenarios 1, 2, 3, run pinned strict OpenSpec and relevant repository gates, then archive the completed change.
