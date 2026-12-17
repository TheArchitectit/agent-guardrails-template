# QA-05 Go advisory scan evidence

**Comparison baseline:** `e4f9b26`
**Scan platform:** Linux/amd64
**Scanner:** official `govulncheck` v1.10.0

Two scans are recorded here. The first is the original QA-05 remediation
against the 2026-11-24 vulnerability database. The second is the 2026-12-17
re-scan that cleared the advisories published on 2026-12-08, which had made
the previously pinned toolchain source-reachable again.

## Original remediation (database 2026-11-24 15:56 UTC)

The baseline source at `e4f9b26` matches the source reviewed for the initial
QA-05 audit. The before and after scans used the same vulnerability database.
From the `mcp-server/` module root, the scan command is:

```sh
GOTOOLCHAIN=local govulncheck ./...
```

The baseline used Go 1.25.5. The updated scan used Go 1.26.11. Govulncheck
reported these reachability tiers:

| Toolchain | Source-reachable findings | Imported-package findings without an apparent call path | Required-module findings without an apparent call path |
|---|---:|---:|---:|
| Go 1.25.5 | 45 | 19 | 39 |
| Go 1.26.11 | 0 | 0 | 4 |

The updated residuals were module-only findings: one in `golang.org/x/crypto`,
two in `golang.org/x/net`, and one in `github.com/mark3labs/mcp-go`. The scan
does not report standardized severity or CVSS values; these counts describe
govulncheck reachability classifications only.

The source and toolchain updates included `github.com/jackc/pgx/v5` 5.9.2,
`github.com/klauspost/compress` 1.20.2, `github.com/labstack/echo/v4` 4.16.3,
`golang.org/x/net` 0.60.0, and `golang.org/x/text` 0.42.0. For comparison, the
baseline pinned pgx 5.7.1, compress 1.17.9, Echo 4.13.3, x/net 0.33.0, and
x/text 0.21.0.

### Build and image verification at the original remediation

The MCP module passed `go test -race -count=1 -timeout=15m ./...` with Go
1.26.11, scoped umask 0022, and allowed loopback access. The mutation-kill
package passed in 377.665 seconds. The Team CLI and Go example tests also
passed and met their discovery floors with 9 and 11 tests, respectively.
All three module builds passed with VCS stamping disabled. The nested
workspace's outer Git marker prevented default local VCS stamping.

A Linux/amd64 candidate image was built using a temporary Dockerfile variant
that mounted the combined CA bundle as a BuildKit secret only during APK and
Go dependency downloads. The normal local Docker build could not verify the
proxy's TLS certificate. The temporary mount was scoped to the download
steps. The candidate ran `--version` with network access disabled, and
`go version -m` confirmed Go 1.26.11 and the intended dependency versions.

The production CGO build's module-root scan,
`govulncheck -tags sqlite_omit_load_extension ./cmd/server`, reported zero
source-reachable findings, zero imported-package findings without an apparent
call path, and the same four required-module-only findings listed above. A
binary-mode scan reported those same four because the release binary is
stripped and govulncheck falls back to module information. This behavior is
consistent with the module scan and is not evidence of source call paths. The
read-only dependency enumeration command
`go list -buildvcs=false -mod=readonly -deps -tags sqlite_omit_load_extension ./cmd/server`
listed 388 packages. The packages referenced by the four residual advisories
were absent from that build's import graph.

The candidate also passed the exact AIGGP pin check at `8ccb4467` and the
current `fd2c11f` charset checks.

## 2026-12-17 re-scan (database 2026-12-16 21:59 UTC)

**Vulnerability database:** modified 2026-12-16T21:59:06Z.
**Command:** `GOTOOLCHAIN=local govulncheck -json ./...` from `mcp-server/`.

The 2026-12-08 advisory batch (`GO-2026-7037`, `GO-2026-7039`, `GO-2026-7049`,
`GO-2026-7051`, `GO-2026-7052`) affects the Go 1.26.11 standard library and
`golang.org/x/net` before 0.64.0. The before scan is the CI run at `a7780a1`
with Go 1.26.11 against this database. The after scan is the same module with
the `go` directive at 1.26.12 and `golang.org/x/net` 0.65.0, against the same
database:

| Toolchain | Source-reachable findings | Imported-package findings without an apparent call path | Required-module findings without an apparent call path |
|---|---:|---:|---:|
| Go 1.26.11 (before) | 24 | 15 | 13 |
| Go 1.26.12 + x/net 0.65.0 (after) | 0 | 0 | 1 |

The after scan reported zero source-reachable findings, zero imported-package
findings without an apparent call path, and one module-only finding. That
residual is `GO-2026-6911` in `github.com/mark3labs/mcp-go`; govulncheck
reports no source call path to it.

The dependency update moved `golang.org/x/crypto` 0.57.0 -> 0.61.0,
`golang.org/x/net` 0.60.0 -> 0.65.0, `golang.org/x/sync` 0.23.0 -> 0.25.0,
`golang.org/x/sys` 0.48.0 -> 0.51.0, and `golang.org/x/text` 0.42.0 -> 0.45.0.
The module built with `go build ./...` under Go 1.26.12 on 2026-12-17, and the
module suite passed `go test -count=1 -timeout=20m ./...` under the same
toolchain (the mutation-kill package passed in 97.188 seconds). This re-scan
did not repeat the `-race` run recorded above; it re-ran the package suite
without the race flag.

The Docker builder image is pinned to the verified multi-architecture index
`golang:1.26.12-alpine@sha256:d34389256c71ba781b9caf896befc399bc5327885fe91de8d3edf449a6c04b2c`.
All 32 Go setup steps in `team-validation.yml` and
`team-validation-fleet.yml` read `mcp-server/go.mod`, which declares Go
1.26.12. This aligns CI setup and the builder with the module toolchain.

## Scope

The evidence covers the MCP Go module and the Linux/amd64 server build with
the stated vulnerability database snapshots. The single remaining
module-only finding stays in the dependency graph for subsequent review; it
is not a source-reachable finding and is not counted as a pass.
