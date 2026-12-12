# Repository Guidelines

## Project

Juggernaut is a cross-platform Go CLI that configures Claude Code, Codex, OpenCode, and Grok to use Amazon Bedrock. Binary embeds `bedrock-config.json` — rebuild after editing. Module `github.com/jpvelasco/juggernaut/v5`, public MIT, npm-only as `juggernaut-bedrock` (`scripts/install.sh|ps1` are deprecated stubs). Keep `README.md`, `QUICKSTART.md`, `CONTRIBUTING.md` current when flags/behavior change; never cite gitignored `.research/`, `docs/superpowers/`, `.claude/` as if present in a fresh clone.

`CLAUDE.md` is a pointer to this file — this is the single tracked reference. Keep it accurate when architecture/workflows change.

## Commands

```bash
make build                 # bin/juggernaut (ldflags inject VERSION)
make test                  # go test ./... -v
make test-race             # -race
make test-cover            # coverage.out + total (POSIX tail — see Windows note)
make lint                  # golangci-lint
make fmt vet               # go fmt + go vet
make ci                    # tidy, fmt, vet, lint, test
make codacy                # needs CODACY_API_TOKEN

go test ./internal/schema/... -v
go test ./cmd/... -run TestApply_WritesSettings_IAM -v
cd npm && npm test         # Node >=20, CI uses 24
UPDATE_GOLDEN=1 go test ./cmd/ -run Golden   # only after intentional output change

# Windows: make test-cover uses tail, run instead:
go test ./cmd/ -coverprofile=$env:TEMP\cov.out; go tool cover -func=$env:TEMP\cov.out | Select-Object -Last 1
```

Hooks: `scripts/setup-hooks.ps1` (Windows) or `bash scripts/setup-hooks.sh` (Linux/macOS). PowerShell 7 is default shell on Windows; keep scripts cross-platform.

## Architecture

- `main.go` embeds Bedrock config → `cmd.Execute()` (Cobra).
- `cmd/` — commands, hidden `launch`/`launch-cli`/`auth-token`, shared helpers (`helpers.go`). `models.go` (`models check` release gate) and `model_catalog.go` (`models refresh`/`list`, cache `~/.juggernaut/model-catalog.json` per account+region). `logs.go` (`logs export` writes a redacted diagnostic zip; `--raw` is opt-in).
- `internal/provider/` — `Provider` interface + 4 implementations (`claude`, `codex`, `opencode`, `grok`). `base.go:BaseProvider` supplies `Name`, `BinaryNames`, `ConfigFormatName`, `ActivationMarkers`, `Supports`; providers override `ConfigPath`, `OwnsConfig`, `NativeManagedKeys`, `DeepMergeKeys`, `OwnedSubKeys`, `BuildConfig`, `LaunchSpec`. New CLI = one file + `register()` in `provider.go`; new knobs = `Capability`, not `if cli=="..."` in `cmd/`.
- `internal/config/` — atomic JSON/TOML merge, removal, locking, backups. Respects `DeepMergeKeys`/`OwnedSubKeys` for nested tables.
- `internal/activation/` — marked shell blocks (one per CLI, coexist in same profile) + owner-only runtime fallback `~/.juggernaut/runtime/` + launch wrapper that resolves real CLI binary and avoids recursion.
- `internal/schema/` — builds/validates Claude managed settings (`settings.json`).
- `internal/bedrock/` — loads embedded/test Bedrock config. `bedrock-config.json` is Claude-only (non-Claude providers render from live discovery + shared token).
- `internal/keychain/` — shared bearer token; `*WithFallback` methods are the real path (handles 2560-byte Windows Credential Manager limit via versioned owner-only file). Bare `Set`/`Get`/`Delete` are keychain-only.
- `internal/discovery/` — only package importing `aws-sdk-go-v2`.
- `internal/safepath/` — containment + owner-only FS ops. Use for anything under user-controlled bases.
- `internal/redact/` — diagnostic-bundle privacy: tokens, account IDs, home paths, emails, hostnames, LAN IPs → stable placeholders.
- `npm/` — launcher + platform packages.

Config paths: Claude `~/.claude/settings.json` (user) / `./.claude/settings.json` (project) — the only CLI with both scopes; Codex `~/.codex/config.toml` / `./.codex/config.toml` via the built-in `amazon-bedrock-runtime` provider (`[model_providers.amazon-bedrock-runtime.aws]` region table; requires Codex ≥ 0.153.4 — apply/doctor warn on older binaries); OpenCode `~/.config/opencode/opencode.json` / `./opencode.json` via `provider.amazon-bedrock` (region + discovered `models` + `whitelist`, omitted when discovery finds no supported models — never `null`/`[]`); Grok `~/.grok/config.toml` user-only (`base_url=https://bedrock-runtime.{region}.amazonaws.com/openai/v1`, model `global.xai.grok-4.7`; `[auth] auth_provider_command` is `juggernaut auth-token` for `--auth=bedrock-api-key` and `juggernaut auth-token --iam --region=<region>` for IAM — Grok only speaks bearer auth, so IAM mints a short-term Bedrock API key via `internal/discovery.MintBedrockToken`). Launch reads `juggernaut.auth.mode` from project then user for non-Claude CLIs (token-gated only for API-key mode).

**Codex/OpenCode auth-mode sidecars:** both clients validate native keys (Codex warns by default and rejects unknown keys with `--strict-config`). Their `juggernaut.auth` block lives in an owner-only `.juggernaut.json` next to the config: Codex `~/.codex/.juggernaut.json` / `./.codex/.juggernaut.json`; OpenCode `~/.config/opencode/.juggernaut.json` / `./.juggernaut.json`. Tokens stay in the keychain. Neither provider's `NativeManagedKeys` includes `juggernaut`; Claude/Grok retain in-file metadata. `SidecarAuthSource` and the shared sidecar helpers own persistence and migration. `resolveLaunchConfigPaths` orders project sidecar/config before user sidecar/config, preserving legacy project precedence during partial migration. Apply/profile/endpoint resolution and scope-filtered doctor read the selected scope. `ConfigPlan.ResolvedRegion` carries provider region corrections into metadata. Apply saves the sidecar under the config lock before removing a managed legacy in-file block; a sidecar failure aborts the native config write. Uninstall removes the matching sidecar and leftover in-file metadata. Codex legacy-provider cleanup receives the target endpoint explicitly rather than reading metadata from the vendor config.

## Constraints

- Reuse `cmd/helpers.go`; don't duplicate. Use `internal/safepath` for user-controlled paths.
- Preserve unknown user config. Nested provider tables must use `DeepMergeKeys`/`OwnedSubKeys` — never replace whole table.
- Claude managed keys: `env`, `model`, `modelOverrides`, `fallbackModel`, `effortLevel`, `alwaysThinkingEnabled`, `skipWebFetchPreflight`, `permissions`. Uninstall removes only managed keys.
- Never install/overwrite/move/symlink/delete an unknown file matching a managed CLI binary. Activation blocks for different CLIs must coexist.
- Bearer token is shared across providers. Uninstalling one non-Claude provider must not delete it; Claude `--scope=project` uninstall must not either while user-scope or non-Claude configs remain.
- Keep `VERSION`, `bedrock-config.json:version`, `cmd/root.go:Version` in sync (CI verifies).
- `go.mod` is the source of the Go toolchain version; CI and release workflows use `go-version-file: go.mod`, so no separate workflow pin is needed. The 1.26.10 pin was introduced for GO-2026-6809 (`crypto/x509`); 1.26.11 also fixes GO-2026-6859 (`net/http`). Keep the module on the latest security-patched supported Go 1.26.x patch.
- `apply --auth` is validated before any write — only `iam` or `bedrock-api-key` accepted (`validateAuthFlag`).
- Claude user-scope apply writes only non-secret runtime state to `~/.juggernaut/runtime/`; project apply must not create global fallback, and tokens must never be written there; user-scope uninstall removes it.
- `apply --mode=auto` writes `CLAUDE_CODE_ENABLE_AUTO_MODE=1` but must warn unless active model is Opus 4.7+ (incl. Opus 5).
- `--fallback-model`, `--service-tier`, `--always-thinking`, `--effort`, `skipWebFetchPreflight` are managed; omitting `--effort` writes only the native `effortLevel` default. An explicit `--effort` pins the environment, and fixed levels also persist as native `effortLevel`.
- Preserve compat for `launch`/`launch-cli`, hidden `auth-token`, deprecated flags, and exit-code passthrough (`Execute()` exits with wrapped CLI's status; launch commands silence cobra error/usage).
- Codex managed launches use `LaunchSpec.PrepareArgs` to add `--no-daemon` only if the resolved binary's `--help` advertises it. This prevents a stale shared daemon from ignoring launch-time AWS credentials. The callback runs only when this target has managed auth metadata (not merely another CLI's config). Preserve explicit `--remote`, `agents`, `app-server`, and `remote-control` invocations, and pass older binaries through unchanged. Never restart another session's daemon automatically; verify interactive TUI startup, not only `codex exec`.
- Grok only speaks bearer auth: IAM applies wire `[auth] auth_provider_command = "juggernaut auth-token --iam --region=<region>"`, which mints a short-term Bedrock API key from the AWS credential chain (`internal/discovery.MintBedrockToken`). The region is embedded in a command Grok runs through `sh -c`, so it must stay shell-safe (`grokRegionRE`); never widen that regex — `TestGrokRegionRE` in `internal/provider/grok_test.go` enforces this.
- All CLIs default to `bedrock-runtime` and support opt-in `--endpoint=mantle`. Codex mantle uses its native `amazon-bedrock` provider; OpenCode mantle uses V2 `providers.amazon-bedrock-mantle` with `@opencode/ai/providers/amazon-bedrock/mantle/responses`, `settings.region`, and an explicit `/openai/v1` baseURL. Both use native IAM signing or the shared bearer token. Bare OpenAI Responses model/region facts live in `internal/provider/mantle_openai.go`; default mantle model is GPT-6 Astra. OpenCode's runtime output is unchanged. Its managed keys include both `provider` (runtime) and `providers` (mantle); endpoint switches remove only the inactive owned provider entry. Auth stays in the sidecar; endpoint re-apply reads the selected scope's sidecar.
- v5 Codex configs on the custom `amazon-bedrock` provider id without `juggernaut.auth.endpoint=mantle` remain legacy: plain `apply` migrates to runtime and removes the old table. An explicit mantle migration removes the old custom overrides but keeps the new native `aws.region`. New opt-in mantle configs are never classified as v5. Codex ≥ 0.153.4 is required (apply/doctor warn on older binaries). After upgrading a legacy catalog, run `juggernaut models refresh --source native --region <region>`.
- Suppressions (`//nolint`, `#nosec`, `// nosemgrep`) require rationale in `docs/ci-suppressions.md`; prefer code fix over suppression.

## Testing

Add focused tests per behavior change; run affected package before full suite.

- `internal/testhome.NewTestHome(t)` sets both `HOME` and `USERPROFILE` (Windows needs both).
- `internal/testutil` — `CaptureStdout`, `WithStdin`, `NestedMapChain`, `ParseJSON`, `OwnedJuggernautBlock`, `SkipIfNoKeychain`. Isolate keychain tests with `JUGGERNAUT_KEYCHAIN_SERVICE`; skip when no backend.
- `cmd` helpers: reuse `cmd/apply_test_helpers_test.go` + `coverage_batch{1,2}_test.go` — `setupApplyTest(t)` (fake home + mock PS runner), `setupApplyTestWithReset`, `captureStdout`/`captureStderr`, `mockPSRunner`/`mockPSOutputJSON`, `noHomeEnv`, `blockCredentialWrite`, `chdirTo`, `withBrokenEmbeddedConfig`, `swapActiveModelsForWrite`, `writeTempBedrockConfig`, `stubProvider` family.
- `homeDir()` failure: clear env with `noHomeEnv`, assert via `assertHomeDirError` (message is `$HOME` vs `%userprofile%` per OS).
- `models --write` tests must `chdirTo` a temp dir with a `bedrock-config.json` copy — never mutate repo-root fallback.
- No `t.Parallel()` in `cmd` — `os.Chdir` is process-global.
- `cmd/launch_exitcode_test.go:TestMain` re-execs with `JUGGERNAUT_TEST_WRAPPER_CHILD=1` to assert `Execute()` exit-code translation. Never set that var elsewhere.
- `captureStdout` drains only after `fn()` returns — large output deadlocks at pipe-buffer size; use concurrent-drain `captureStreaming` (`cmd/show_order_test.go`).
- Tests never call AWS. `cmd/models.go` + `cmd/model_catalog.go` expose discovery as package vars for swapping.
- `cmd/golden_test.go` diffs Claude apply output byte-for-byte against `cmd/testdata/golden/`.
- Cobra global flag state persists across `ExecuteArgs()` calls — use `resetFlags()` when adding/changing flags.

Irreducible coverage floor: new tests must cover a real error/platform branch or documented edge case — no `_ = fn()` smokes. Prefer one strong failure test over many shallow ones. `coverage_gaps_*_test.go` changes must state the exact branch in the PR description. Verify `go test <pkg> -coverprofile` before/after pruning.

## CI & Git

Before handoff: `go test ./... && go vet ./... && git diff --check` (or `make ci` when tools available). Never commit `bin/`, `coverage.out`, or build artifacts.

CI (`.github/workflows/`): `ci.yml` — `Lint` and `Lint (Windows)` (golangci-lint v2.15.0), `Vulnerability scan`, `Build` and `Test` (ubuntu + windows on PRs; macOS also runs on pushes and manual CI runs on `main`; race detector on the non-Windows legs; Windows coverage strips `\r`), `gosec`, `Trivy`, and on pushes and manual CI runs on `main`, `Coverage upload` (OIDC Codecov merge across all OS legs, then a Linux coverage floor from repo variable `COVERAGE_FLOOR`, default 65) and `Codacy upload`. `pii-gate.yml` — `pii-gate`. `ci-extra.yml` — `npm-test` (Node 24), `shellcheck`, `goreleaser snapshot`; these live outside `ci.yml` on purpose because `fundamentum apply` rewrites that file wholesale (jpvelasco/fundamentum#348). Also `codeql.yml`, `socket.yml`, `octopus.yml`, and `dependabot-auto-merge.yml` (patch/minor Dependabot PRs only; never `release.yml` or any workflow that runs `npm publish`). **Merge-blocking** (ruleset `protect-main` required contexts, display-case): `Lint`, `Vulnerability scan`, `Build (ubuntu-latest)`, `Build (windows-latest)`, `Test (ubuntu-latest)`, `Test (windows-latest)`, `gosec`, `Trivy`, `pii-gate`, `npm-test`, `shellcheck`. Informational: `Lint (Windows)`, `goreleaser snapshot`, the upload jobs, Codacy, Octopus, and Socket Security — App lag/outage must not freeze merges. Codecov (`codecov.yml`: project `auto` with 1% drift tolerance, patch 90%) is likewise soft. The macOS upload uses Python 3.14 for the Codecov CLI's `test-results-parser` wheel.

Hooks (`.githooks/`): `commit-msg` — single-type Conventional Commit (`type(scope?): description`, `docs+test:` rejected); `pre-commit` — fails if `go fmt`/`go mod tidy` would change staged files; `pre-push` — warns if changed Go file gains a 0.0%-coverage function (bypass `git push --no-verify`, but Codecov patch gate is authority).

`main` protected by ruleset `protect-main` (not classic branch protection — `branches/main/protection` 404s; query `gh api repos/jpvelasco/juggernaut/rulesets`). Blocks deletion/non-fast-forward, requires PR with resolved threads (0 approvals), strict status checks, no bypass actors. `protect-version-tags` guards `v*`. Settings in `.github/GITHUB_SETTINGS.md`. Never delete `legacy/v3`.

Conventional commits: `feat:`, `fix:`, `refactor:`, `test:`, `docs:`, `chore:`. Tags `v*` trigger release + npm OIDC publish — don't create/push unless requested. Feature branches off `main`; squash-merge unless history matters; inspect `git status`/`diff` before editing and preserve unrelated changes.
