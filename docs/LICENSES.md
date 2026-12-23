# Licences

Check here before adding a dependency, then add a row. Allowed in flagwire's binary and in the
code it generates: **MIT, Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, MPL-2.0**. Not allowed:
AGPL, GPL, BUSL, SSPL, non-commercial licences. Unmodified tools that only run beside flagwire
(flagd in a container, `git`, `gh`, `kubectl`) are listed but are not linked into anything.

"Checked" means someone read the licence file at that version; "to check" means it must be read
before the dependency is added.

## flagwire's own dependencies (`src/go.mod`)

| Module | Version | Licence | Status | Why |
|---|---|---|---|---|
| Go standard library | 1.27 | BSD-3-Clause | checked | everything by default |
| `golang.org/x/tools` (`go/packages`, `go/ast/astutil`) | v0.53.0 | BSD-3-Clause | checked 2026-12-01 (LICENSE at v0.53.0) | loading packages with types (spec 9.2) |
| `golang.org/x/sync` (`errgroup`, required by x/tools) | v0.25.0 | BSD-3-Clause | checked 2026-12-01 (LICENSE at v0.25.0) | transitive dependency of x/tools |
| `golang.org/x/mod` (`semver`, required by x/tools) | v0.43.0 | BSD-3-Clause | checked 2026-12-01 (LICENSE at v0.43.0) | transitive dependency of x/tools |
| `github.com/BurntSushi/toml` | v1.6.0 | MIT | checked 2026-12-10 (COPYING at v1.6.0) | reading `flagwire.toml` (spec 9.2) |
| `github.com/zalando/go-keyring` | v0.2.8 | MIT | checked 2026-12-23 (LICENSE at v0.2.8); added by S14 | the OS keychain (tier 2, `auth`) |
| `github.com/godbus/dbus/v5` (required by go-keyring, Linux) | v5.2.2 | BSD-2-Clause | checked 2026-12-23 (LICENSE at v5.2.2); added by S14 | transitive dependency of go-keyring |
| `github.com/danieljoos/wincred` (required by go-keyring, Windows) | v1.2.3 | MIT | checked 2026-12-23 (LICENSE at v1.2.3); added by S14 | transitive dependency of go-keyring |
| `golang.org/x/sys` (required by both) | v0.50.0 | BSD-3-Clause | checked 2026-12-23 (LICENSE at v0.50.0); added by S14 | transitive dependency of go-keyring |

## Added to the user's module by `apply` (and so present in their binary)

| Module | Version | Licence | Status |
|---|---|---|---|
| `github.com/open-feature/go-sdk` | v1.20.0 | Apache-2.0 | checked 2026-11-09 (LICENSE at v1.20.0) |
| `github.com/open-feature/go-sdk-contrib/providers/ofrep` | v0.1.7 | Apache-2.0 | checked 2026-11-09 (LICENSE at providers/ofrep/v0.1.7) |
| `golang.org/x/sync`, `golang.org/x/text` (required by go-sdk) | as go-sdk pins | BSD-3-Clause | to check |
| `github.com/go-logr/logr` (required by ofrep) | as ofrep pins | Apache-2.0 | to check |

The go-sdk's other requirements (`godog`, `testify`, `goleak`, `mock`, and through `godog` the
HashiCorp MPL-2.0 modules) are used by its own tests and are not compiled into an app.

## Test fixtures only

| Module | Version | Licence | Status |
|---|---|---|---|
| `github.com/go-chi/chi/v5` | v5.5.0 | MIT | checked 2026-11-09 |
| `github.com/gin-gonic/gin` | not downloaded (the fixture doesn't type-check on purpose) | MIT | n/a |

## Tools beside flagwire

| Tool | Version | Licence | Use |
|---|---|---|---|
| flagd (`ghcr.io/open-feature/flagd`) | v0.18.2 (`sha256:a1b6de22ef4f8a4f10af2f9d0009ccef946d707d4211db342f0f2422778b764a`, Q5) | Apache-2.0 | the flag server in the demo |
| OpenCode | see `docs/STACK.md` | MIT (to check at the pinned version) | the coding agent's harness |
| LM Studio | 0.4.29 | proprietary (terms to check) | serves the local model; not shipped |
| Qwen3.8 27B weights, GSQ RCO IQ3_S quantisation (`ISTA-DASLab/Qwen3.8-27B-GSQ-RCO-GGUF`) | see `docs/STACK.md` | Apache-2.0: the quantised weights inherit the base model's licence (their model card); Qwen3.8-27B is Apache-2.0 ([eWeek](https://www.eweek.com/news/alibaba-qwen3-8-27b-license-apac-china/), [NVIDIA's catalog](https://catalog.ngc.nvidia.com/orgs/nim/qwen/models/qwen3.8-27b/)). Checked 2026-11-26 | the coding model; not shipped. The GSQ-RCO tooling has its own repository licence and isn't used here |
