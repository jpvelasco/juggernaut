# Changelog

All notable changes to Juggernaut will be documented in this file.

## [Unreleased]

## [6.7.2] - 2027-01-01

**Patch release.** Updates credential storage and the AWS SDK used by the CLI.

### Fixed

- **Windows Credential Manager.** The keyring library now reads UTF-16
  credentials saved by `cmdkey` or the Credential Manager UI.
- **macOS Keychain.** The keyring library now reports an error when a write
  exceeds the input limit of the macOS `security` command.

### Other

- **AWS SDK for Go.** Updated the core SDK to v1.51.2 and the Bedrock client
  to v1.77.3.
- **Coverage reporting.** CI now refreshes Codacy coverage weekly, including
  weeks when only automated dependency updates land.

## [6.7.1] - 2026-12-12

**Patch release.** Updates the Go toolchain and AWS SDK used by the CLI.

### Fixed

- **AWS configuration parsing.** The updated AWS SDK fixes a panic when a value
  in a shared AWS config or credentials file consists of a single quote.

### Other

- **Go runtime and system calls.** Release binaries use Go 1.26.12, which
  includes `net/http` security fixes, and `golang.org/x/sys` v0.51.0.
- **Coverage reporting.** Maintainers can refresh Codecov and Codacy reports by
  running CI manually on `main`. The macOS uploader uses Python 3.14 so its
  coverage report reaches Codecov.

## [6.7.0] - 2026-12-08

**Feature release.** Restores release checks and expands coverage for credential
storage and Grok configuration.

### Verification

- **Package and build checks.** CI runs the npm launcher tests, checks shell
  scripts with ShellCheck, and builds a GoReleaser snapshot for every supported
  platform.
- **Credential and region handling.** Keychain tests use a separate service for
  each test. New Grok tests verify that region values containing shell
  metacharacters are rejected.

### Other

- **Dependency updates.** Updates the interactive setup libraries `huh` and
  `bubbles` to 1.0.1. Eligible Dependabot patch and minor updates can now merge
  after required checks pass.

## [6.6.5] - 2026-11-24

**Patch release.** Fixes Claude Code reverting an interactive effort choice to `high`.

### Fixed

- **Claude Code remembers your `/effort` selection.** Running `juggernaut apply`
  without `--effort` now sets a native default that you can change in Claude Code.
  To clear an existing Juggernaut effort pin, reapply to the same scope without
  `--effort` and restart Claude Code. Passing `--effort` explicitly still pins the level.

### Other

- **macOS coverage uploads use Python 3.13.** This restores compatibility with
  the Codecov uploader on GitHub-hosted runners.
- **Dependency updates.** Updated the Go toolchain to 1.26.11, refreshed the AWS
  SDK for Go and other Go dependencies, and updated the CodeQL and Go setup actions.

## [6.6.4] - 2026-11-04

**Patch release.** Fixes the first-run setup prompt discarding `--region` and
`--opusplan`, plus a CI security hardening and test hygiene; no other behavior
changes.

### Fixed

- **First-run setup keeps `--region` and `--opusplan`.** Accepting the setup
  prompt with Enter returned an empty region and `opusplan=false`, silently
  discarding the values passed to `apply` on a first run. The prompt now starts
  from the caller's values.

### Documentation

- **Audit trail for the 2026-11-03 Codacy dismissals re-check.** Records the
  re-check outcome. Docs only.

### Other

- **Octopus review runs on `pull_request`.** It previously ran on
  `pull_request_target`, which gave fork PRs a base-repo token with
  `pull-requests: write` while the fork's diff went to an external review
  service. Fork PRs now get a read-only token. CI-only change.
- **First-run prompt test no longer depends on `TERM`.** The test failed under
  `TERM=dumb`, where huh falls back to line prompts. The form now runs through a
  seam and the test asserts the prompt path directly. Test-only.
- **Go module dependency bumps.** Dependabot group update across eight modules.

## [6.6.3] - 2026-10-27

**Patch release.** Maintenance: CI modernization and static-analysis
cleanup; no behavior changes.

### Other

- **CI toolchain and dependabot modernization.** golangci-lint v2.12.2 →
  v2.15.0 on both lint jobs (the older binary's embedded type-checker
  misbehaves under newer toolchains), dependabot now tracks Go modules
  and groups codeql-action bumps so init/analyze never split, and
  `codeql.yml` moves to the current template form with autobuild for Go
  while keeping javascript-typescript active for the JavaScript shipped
  in `npm/`. CI-only change; no runtime behavior.
- **Static-analysis suppressions documented and annotated.** The
  `// nosemgrep` ledger now covers every known false-positive site
  Codacy flags (directory permissions on `MkdirAll 0o700` fixtures,
  test-fixture file reads, net/url query parsing misread as SQL, the
  resolved-binary `--help` probe in `prepareCodexLaunch`), and `Lizard`
  is dropped from the local Codacy config so Opengrep runs. Comments
  and docs only; no runtime behavior.

## [6.6.2] - 2026-10-24

**Patch release.** Maintenance: CodeQL action bump and no behavior changes.

### Other

- **CodeQL action 4.38.3 → 4.39.1.** Both `init` and `analyze` in
  `codeql.yml` now pin `v4.39.1` (`9b325408…`), which updates the default
  CodeQL bundle to 2.27.3. CI-only change; no runtime behavior.

## [6.6.1] - 2026-10-24

**Patch release.** The model catalog binding survives SSO token rotation,
and a scope miss no longer silently degrades apply.

### Fixed

- **The credential scope is stable across SSO logins.** The scope
  fingerprint hashed the raw bytes of every file in `~/.aws/sso/cache` —
  access tokens, client registrations, and expiries that rotate on every
  `aws sso login` — so the model catalog binding missed after each login
  cycle and apply silently wrote configs without discovered models or a
  picker whitelist. The fingerprint now hashes only the SSO cache's
  identity fields (`accountId`, `startUrl`, `region`): account and portal
  switches still re-scope; routine logins do not. Existing bindings
  re-scope once on upgrade — re-run `juggernaut models refresh --region
  <region>` after upgrading.
- **Apply warns when the catalog cache has no binding for the current
  credential scope.** Instead of silently omitting discovered models,
  apply now points at `models refresh` whenever a cache exists but the
  current scope/region has no entry.

## [6.6.0] - 2026-10-24

**Feature release.** Plain applies stop resetting OpenCode's and Codex's
native default model, and uninstall removes only the defaults Juggernaut
actually wrote.

### Added

- **OpenCode keeps its default model on plain applies.** OpenCode's root
  `model` is the CLI's own native setting, so an apply without `--model`
  now preserves whatever default is configured — the user's own or a
  previously pinned one — instead of pinning the convenience default. A
  fresh config still seeds `gpt-oss-120b`, an explicit `--model` still
  claims the key, endpoint switches replace a default that would dangle,
  and a foreign config's existing model no longer collides on a plain
  apply.
- **Codex keeps its default model on plain applies.** The same contract
  adapted to Codex's provider-bound model: a plain apply preserves a
  default Codex can serve through the pinned Bedrock runtime (the
  sol/luna/astra/terra families in the endpoint's shape); foreign or
  cross-endpoint values fall back to the working convenience default,
  and v5 migration behavior is unchanged.
- **`glm-5.3` convenience alias for OpenCode.** `apply --cli=opencode
  --model=glm-5.3` resolves to the `global.zai.glm-5.3` cross-region
  inference profile without the passthrough warning.

### Fixed

- **Uninstall removes only the defaults apply wrote.** OpenCode and Codex
  record the root model they write in the auth sidecar, and uninstall
  removes the key only while it still equals that record — a user's own,
  preserved, or later-edited default survives, as does a native OpenCode
  `amazon-bedrock` default that shares the runtime prefix with
  Juggernaut's writes. Mantle-era leftovers remain always removed.
- **Pre-record installs no longer leave an orphaned model behind.**
  Installs made before the written-model record shipped are cleaned up
  on uninstall too: Codex removes any Bedrock inference-profile ID its
  pinned provider made routable, and OpenCode removes its seeded
  convenience default. A user's own value still survives (#523).

## [6.5.2] - 2026-10-23

**Patch release.** Keeps managed Codex sessions from using stale
AWS credentials in a shared background server.

### Fixed

- **Interactive Codex uses the current AWS environment.** Juggernaut
  adds `--no-daemon` when supported, keeping the saved profile or
  injected bearer token in the session process instead of attaching
  to a stale daemon.
- **Existing server workflows remain available.** Explicit remote
  connections and daemon-management commands pass through unchanged.
  Older Codex versions retain their existing invocation, and running
  shared sessions are not restarted or interrupted.

## [6.5.1] - 2026-10-23

**Patch release.** Removes Codex’s unrecognized-setting warning while
preserving Bedrock authentication and configuration migration.

### Fixed

- **Codex auth metadata no longer lives in `config.toml`.** An owner-only
  `.juggernaut.json` beside the config stores the auth mode, AWS profile,
  region, and endpoint. Plain apply migrates older metadata, removing the
  `juggernaut is ignored` warning and allowing `--strict-config`.
- **Project authentication retains precedence during migration.** A migrated
  user sidecar cannot override a legacy project config. Apply and
  scope-filtered doctor read metadata from the selected scope.
- **Sidecar persistence protects authentication state.** Metadata records
  the provider’s resolved region. If saving the sidecar fails, apply aborts
  before removing the legacy in-file metadata.

## [6.5.0] - 2026-10-23

**Feature release.** Adds opt-in Mantle routing for Codex and OpenCode V2,
named AWS profile support, and a Go toolchain security update.

### Added

- **Codex and OpenCode V2 can opt in to Mantle (fixes #497).**
  `apply --endpoint=mantle` configures native Responses providers with
  bare OpenAI model IDs, defaulting to GPT-6 Astra. Both clients support
  native IAM signing and the shared Bedrock API key. Model-specific region
  checks reject CRIS IDs and select a serving region. Runtime remains
  the default, and v5 migration behavior is preserved.
- **Named AWS profiles across IAM authentication paths (fixes #510).**
  `apply --profile <name>` validates and saves a local AWS profile for
  launch and token generation. Re-apply preserves the selection;
  `--no-profile` clears it. An exported `AWS_PROFILE` takes precedence
  when launching the CLI.

### Fixed

- **Doctor diagnoses unusable saved IAM profiles.** Missing or renamed
  profiles now produce actionable diagnostics, including how to select
  another profile or clear the saved selection.
- **Go toolchain updated to 1.26.10.** Incorporates the standard-library
  `crypto/x509` fix for GO-2026-6809.

### Changed

- **Mantle diagnostics cover Codex and OpenCode.** Doctor validates native
  routing, model, and region settings before checking endpoint reachability.
  OpenCode endpoint selection uses the selected scope's auth sidecar,
  and endpoint switches preserve other providers.

## [6.4.0] - 2026-10-19

**Minor release.** Adds opt-in `bedrock-mantle` routing for Claude Code and
Grok, IAM authentication for Grok, and advances the default model rosters to
Claude 5.5, GPT-6.1 Sol, and Grok 4.7.

### Added

- **Claude Code can opt in to the `bedrock-mantle` endpoint (starts #497).**
  `juggernaut apply --cli=claude --endpoint=mantle --model=anthropic.<id>`
  writes `CLAUDE_CODE_USE_MANTLE=1` alongside `CLAUDE_CODE_USE_BEDROCK=1`,
  persists the choice in `juggernaut.auth.endpoint`, preserves mantle model
  pins on re-apply, rejects runtime-format pins (CRIS prefixes and version
  suffixes) for mantle, and routes unsupported regions to a mantle-served
  region. `doctor` probes the mantle endpoint. Runtime stays the default;
  Codex and OpenCode remain runtime-only for now.
- **Grok can opt in to the `bedrock-mantle` endpoint (continues #497).**
  `juggernaut apply --cli=grok --endpoint=mantle` writes a bare foundation
  model ID (`xai.grok-4.6` by default, or the mantle-only `xai.grok-4.3`) on
  `https://bedrock-mantle.{region}.api.aws/openai/v1` with the Responses wire
  API and a recorded `juggernaut.auth.endpoint`. Mantle serves no CRIS
  profiles, so cross-region IDs are rejected. Apply routes an unserved region
  to one the selected model is served in (one warning), a plain re-apply keeps
  the endpoint, `--endpoint=runtime` switches back and clears the mantle-only
  `api_backend` and `reasoning_summary`, and runtime applies now reject
  mantle-only Grok 4.3 with a pointer to `--endpoint=mantle`.
- **Grok now authenticates with IAM on both Bedrock endpoints.** The Grok CLI
  only speaks bearer auth and cannot sign SigV4, so `--auth=iam` used to write
  a config Grok could not use — it fell back to an interactive xAI sign-in
  ("Not signed in"). `juggernaut auth-token --iam` now mints a short-term
  Bedrock API key from the default AWS credential chain (a SigV4-presigned
  `CallWithBearerToken` URL, capped at 12 hours and at the credentials'
  remaining lifetime), and Grok's `[auth]` provider runs it:
  `juggernaut auth-token --iam --region=<region>`. The region is validated to
  stay shell-safe, and `--auth=bedrock-api-key` keeps reading the keychain
  key.

### Changed

- **Runtime-routed CLIs no longer offer mantle-only models (fixes #496).**
  OpenCode's `whitelist`, Codex's GPT-5.6 family filter, and Grok's `xai.grok-`
  filter now reject catalog entries AWS serves only on `bedrock-mantle`
  (Claude Mythos 5, Gemma 4, GPT-5.4/5.5, the Daybreak GPT-5.6 variants, and
  Grok 4.3, which is now reachable through Grok's mantle opt-in instead).
  Runtime model lists and configs for supported models are
  unchanged; Claude Mythos 5.1 (runtime-only) and Grok 4.6/4.7 remain
  selectable.
- **Docs no longer describe the AWS `bedrock-mantle` endpoint as dead
  (fixes #498).** Juggernaut v6 removed its own Mantle routing; the endpoint
  remains a live AWS offering. Claude Code and Grok can opt in with
  `--endpoint=mantle`; Codex/OpenCode support is tracked in #497.
- **Grok default advances to Grok 4.7 (fixes #494).** `--cli=grok` now writes
  `global.xai.grok-4.7` (from 4.6) and records the AWS-published 524,288-token
  shared context window. Each documented Grok model carries its own card facts:
  4.6 keeps its 500K window, and the Iron Fist region check now uses the model
  card's source regions for the selected profile (global vs `us.`) instead of a
  three-region list — EU/APAC users keep their region where the global profile
  is documented. Other `xai.grok-*` IDs remain selectable verbatim.
- **Codex default advances to GPT-6.1 Sol; the roster tracks the GPT-6
  generation (fixes #495).** `sol` is now `global.openai.gpt-6.1-sol` (was
  GPT-5.6), `luna` is `global.openai.gpt-6-luna`, and `astra`
  (`global.openai.gpt-6-astra`) joins the roster. `terra` stays on GPT-5.6
  (`global.openai.gpt-5.6-terra`) — there is no GPT-6 Terra. Raw IDs from all
  three families (`gpt-6.1-sol`, `openai.gpt-6-astra`, `gpt-5.6-terra`, ...)
  continue to normalize to the callable `global.` inference-profile ID, and the
  region check now uses each model's current documented global-profile
  availability (31 regions for GPT-6.x, 29 for GPT-5.6). Previous-generation
  models remain selectable by passing a raw model ID to `--model`.
- **Default Claude models advance to the 5.5 generation (fixes #491).** The
  primary/Sonnet default becomes `global.anthropic.claude-sonnet-5-5`, the
  default Opus override `global.anthropic.claude-opus-5-5`, and the
  fast/subagent model `global.anthropic.claude-haiku-5-5` (from Sonnet 5 /
  Opus 5 / Haiku 4.5). All three are 1M-context, 128K-output models; Haiku 5.5
  is the first Haiku with effort controls and now declares supported
  capabilities so Claude Code offers effort levels for it. Opus 5.5's adaptive
  thinking is always on and cannot be disabled. Fable stays at 5.1, and prior
  generations remain selectable via `--opus-model`, `--sonnet-model`, and
  `--haiku-model`.

### Fixed

- **Grok's mantle config no longer fails on `reasoning.summary`.** The mantle
  gateway rejects the Responses `reasoning.summary` field, so a Juggernaut-
  written Grok mantle config answered
  `400 invalid_request_error: Unsupported parameter: 'reasoning.summary'`. The
  generated `[model.bedrock-grok]` block now sets `reasoning_summary = "none"`
  as Grok's own Bedrock guidance requires, and switching back to
  `--endpoint=runtime` clears it together with `api_backend`.
- **`apply` accepts every live commercial Bedrock region (fixes #499).** The
  embedded Claude region list now covers every commercial AWS Region where
  Bedrock serves Claude, adding `us-west-1`, `eu-north-1`, `eu-south-1`,
  `eu-south-2`, `ap-southeast-4` through `ap-southeast-7`, `ap-northeast-3`,
  `ap-south-2`, `ap-east-2`, `ca-west-1`, `af-south-1`, and `mx-central-1`;
  GovCloud partitions remain intentionally excluded.

## [6.3.2] - 2026-09-21

**Patch release.** Fixes the PowerShell launch separator bug, makes IAM
connectivity reporting honest, and clears the Codacy permission-mode
findings.

### Fixed

- **`doctor` and the README no longer imply that IAM connectivity validates
  credentials (fixes #470, #472).** `apply --auth=iam` trusts the local AWS
  credential chain and does not send a signed STS or Bedrock request.
  `doctor`'s IAM connectivity check is an unsigned reachability probe.
  API-key mode is probed with the stored bearer token, and only from
  `doctor`, not during `apply`.
- **`apply --dry-run` names the shell profiles it would update (fixes #471).**
  The preview lists the same targets a real apply would write: existing
  profiles, plus bash, zsh, or fish profiles only when that shell is on
  `PATH`. It still never invents `~/.profile`.
- **PowerShell activation keeps the `--` argument separator (fixes #479).**
  On Windows, a bare `Get-Command juggernaut` resolves the npm
  `juggernaut.ps1` shim ahead of `juggernaut.cmd`, and PowerShell strips the
  `--` from `juggernaut launch -- @args`, so the first CLI argument was
  misread as the CLI name and `claude --version` failed with
  `unknown CLI "--version"`. The generated block now resolves juggernaut with
  `Get-Command -CommandType Application` (first match), the application shim
  that preserves `--`. Re-running `apply` rewrites the block in place.

## [6.3.1] - 2026-09-05

### Fixed

- **`doctor` now explains a symlinked config and the runtime-fallback gap
  (fixes #454).** When a provider's config path is a symlink (dotfiles
  repos, synced homes), `doctor` warns that writes pass through the link and
  the durable target may not carry — or may strip — the managed block. And
  when the managed block is absent but a runtime fallback exists, the
  fallback check now says directly-launched CLIs have no Bedrock env and to
  use `juggernaut launch` or re-apply. README/QUICKSTART note that the
  fallback is a wrapper-only safety net.
- **Default Fable pin advances to Fable 5.1 (fixes #459).** `bedrock-config.json`
  now pins `global.anthropic.claude-fable-5-1` (AWS reports it Active since
  2026-09-01) instead of `global.anthropic.claude-fable-5`. The Fable
  convenience alias and its `modelOverrides` entries gain `-5-1` variants so
  either ID resolves to the configured Fable model, and the data-retention
  warning names Fable 5.1. `IsFable5Model` still matches the `-5-1` suffix, so
  the 1M-context detection and warning behavior are unchanged.
- **CLI help lists every supported CLI (fixes #451).** The `--cli` flag help for
  `apply`, `uninstall`, and `doctor` now derives the list from
  `provider.SupportedNames()` instead of hardcoding it, so they no longer claim
  only `claude` (or `claude, codex`) and can't drift when a CLI is added.
- **npm launcher stops implying Windows on ARM is supported (fixes #453).**
  `package.json` advertises `cpu: ["x64", "arm64"]` but no `win32-arm64`
  platform package is built (`.goreleaser.yml` ignores `windows/arm64`), so a
  Windows-on-ARM install exited with a generic "file an issue" error. The
  launcher now emits a targeted "Windows on ARM is not supported; use an x64
  install" message for that platform (treated as a documented gap, not a bug)
  and the npm README documents the gap.
- **OpenCode's `grok-4.6` alias now routes to a servable model (fixes #458).**
  The convenience aliases `grok-4.6` and `grok-4.3` resolved to the bare
  `xai.grok-4.6` foundation ID, which the `bedrock-runtime` endpoint rejects —
  it only serves cross-Region inference profile IDs. Both now resolve to
  `global.xai.grok-4.6`, matching the Grok provider's own normalization.
  Audit note: the other aliases (`glm-4.7`, `glm-5`, `kimi-k2.5`,
  `deepseek-v3.2`, `qwen3-coder`) remain bare foundation IDs — GLM 5 is
  In-Region-only per its model card, and the others are Chat-API-compatible
  foundation IDs that serve in-region.
- **Catalog warning no longer names Mantle (fixes #452).** The
  "was not returned as ACTIVE and available" apply warning referred to the
  Mantle endpoint, which Juggernaut no longer routes through; it now just
  names the region.
- **Scoped uninstalls no longer delete the shared Bedrock bearer token
  (fixes #455).** `uninstall --scope=user` behaved like `--scope=project`:
  a partial removal that must keep the credential the surviving scopes (and
  other CLIs) still reference. Any non-empty `--scope` now leaves the token
  in place.
- **The last remaining CLI's uninstall clears the shared token (fixes
  #456).** The retention survey previously only ran when uninstalling
  Claude, so uninstalling the final configured CLI (Codex, OpenCode, or
  Grok) left the bearer token behind with nothing using it. A full
  (unscoped) uninstall now surveys every provider and removes the token
  only when no Juggernaut-owned config remains anywhere; otherwise it
  prints the existing "token retained" warning naming the surviving CLI.
- **OpenCode config validates against OpenCode's strict schema again (fixes #463).**
  `apply --cli=opencode` was writing an `opencode.json` that OpenCode rejects at
  startup (its config schema is `additionalProperties: false`), so a fresh
  install could not launch `opencode` at all. Two independent violations:
  - **Unknown top-level `juggernaut` key.** The auth-mode metadata block
    (`juggernaut.auth.mode` / `region`) no longer lives inside
    `opencode.json`. Juggernaut now writes it to an owner-only sidecar file next
    to the config — `./.juggernaut.json` (project) or
    `~/.config/opencode/.juggernaut.json` (user). Codex and Grok keep their
    blocks inside their (not schema-validated) TOML configs, unchanged. The
    launch wrapper reads the sidecar the same way it read the in-file block
    before (project then user), and a plain `apply` over a
    v6.2.0–v6.3.0 `opencode.json` strips the now-legacy in-file block and a
    stale null/empty `whitelist` and moves the auth mode to the sidecar.
    `uninstall --cli=opencode` removes the sidecar (and any leftover in-file
    block).
  - **`whitelist: null`.** When live discovery finds no supported models
    (the normal fresh-install case), `opencode.json` now omits `whitelist`
    entirely instead of writing `null` (a nil slice) or `[]` (an empty array
    would hide every model from OpenCode's picker).
- **No behavior change for a multi-CLI box's shared token.** Per-target auth
  precedence is preserved: a Claude-IAM-managed box still injects
  `AWS_BEARER_TOKEN_BEDROCK` when launching an OpenCode target configured with
  `--auth=bedrock-api-key` (the target's own mode wins over Claude's).

## [6.3.0] - 2026-09-05

**Feature release.** Codex now routes through Codex's built-in
`amazon-bedrock-runtime` provider instead of a Juggernaut-managed custom
provider table.

### Added

- **Codex routes via the built-in `amazon-bedrock-runtime` provider.**
  `apply --cli=codex` now writes `model_provider = "amazon-bedrock-runtime"`
  with a `model_providers.amazon-bedrock-runtime.aws` region table and no
  custom `base_url` — SigV4 auth rides Codex's native AWS credential chain,
  and the default model is the CRIS inference-profile ID
  `global.openai.gpt-5.6-sol` (verified in us-east-1, us-east-2, and
  us-west-2).
- **Codex version gate.** Codex CLI 0.153.4 introduced the built-in
  `amazon-bedrock-runtime` provider. `apply` and `doctor` now warn loudly
  when the detected Codex CLI is older than 0.153.4 instead of writing a
  config that would 404 at runtime.

### Changed

- **Legacy `amazon-bedrock` Codex configs auto-migrate on plain `apply`.**
  Any top-level `model_provider = "amazon-bedrock"` (Mantle-era v5) is now
  treated as legacy: a plain `apply` backs up the config, rewrites it to
  `amazon-bedrock-runtime`, and strips the stale
  `model_providers.amazon-bedrock` table. This is Codex-only — OpenCode's
  `provider.amazon-bedrock` table is a different, still-current table and is
  never touched.

### Fixed

- **Grok model IDs normalize to the global CRIS profile.** Bare
  `xai.grok-*` and `grok-*` inputs (including the default) now resolve to
  `global.xai.*` profile IDs — `global.xai.grok-4.6` is the pinned default —
  while an explicit `us.` regional pin is left verbatim. `SupportsModel` and
  the Grok 4.6-only gates (`context_window`, serving regions) now strip the
  CRIS regional prefix, so `global.` / `us.` profile IDs surface in
  `models list --cli=grok` (fixes #457).

### Documentation

- README, QUICKSTART, and AGENTS.md now document the minimum Codex CLI
  (0.153.4) for `amazon-bedrock-runtime` routing and the legacy-config
  auto-migration.

## [6.2.0] - 2026-09-04

### Added

- **`juggernaut logs export` diagnostic bundle.** Writes a local zip of
  version, OS/arch, configured CLI names, relevant env var names, and the
  same `doctor` / `show` data those commands already print. Privacy is on by
  default (tokens, account IDs, home-path usernames, emails, hostnames, and
  LAN IPs become stable placeholders). Pass `--raw` / `--include-secrets`
  only for private/self debugging; that path prints a one-line warning and
  does not also write a redacted sibling file.

### Fixed

- **`show --cli` now displays Codex, OpenCode, and Grok configs.** `juggernaut show`
  was hardcoded to Claude's `settings.json`. It accepts
  `--cli=claude|codex|opencode|grok` (default claude), including `--json`, and
  prints that provider's Juggernaut-managed keys (Claude includes `env` /
  `model` / the `juggernaut` metadata block). Bearer tokens and similarly named
  secret fields are redacted. Providers whose user and project paths coincide
  (Grok) are printed once.
- **OpenCode and Grok IAM/SSO launches no longer demand a Bedrock API key.**
  Apply succeeded with `--auth=iam` (CapNativeAuth), but launch still treated
  OpenCode/Grok as token-gated (`NeedsToken=true`) and Grok always wrote
  `auth_provider_command = "juggernaut auth-token"`. Both now persist
  `juggernaut.auth.mode` like Codex; the wrapper injects a bearer token only
  for `--auth=bedrock-api-key`. Grok's auth-token command is API-key-only.
- **Non-Claude launch reads project-scope auth mode.** The wrapper only probed
  the user-scope config, so a Codex/OpenCode `--scope=project` API-key apply
  was invisible at wrap time. Launch now checks project then user, matching
  the file apply wrote (Claude already did this for settings.json).
- **`apply --auth` now wins on re-apply.** Re-applying used to pass the still-empty named return into auth resolution, so `--auth=iam` / `--auth=bedrock-api-key` was ignored and the previous mode was kept while reporting success.
- **Bare `apply` prompts on a TTY.** First-run with no `--auth` launches the guided prompt when stdin is a terminal. Non-interactive runs (scripts, CI) still use `defaults.auth_mode`. Explicit `--auth` always wins.
- **Activation install failures now fail `apply`.** A failed shell-block install returns a non-zero exit and does not print "Configuration written successfully." Dry-run is unchanged.
- **`--mode=auto` no longer claims the Sonnet-tier default cannot show auto.** Default Sonnet 5 is auto-capable (`schema.IsAutoModeCapableModel`); the switch-model hint is only printed when the resolved default is not.
- **Doctor connectivity probe keeps inference-profile prefixes.** `probe()`
  no longer strips `global.` / `us.` (and other regional prefixes) before
  InvokeModel. The default Haiku pin is a `global.` inference-profile ID;
  stripping it recovered a foundation ID that Bedrock rejects with HTTP 400
  (on-demand throughput isn't supported), so `doctor` false-failed healthy
  Claude installs. Foundation IDs without a prefix are still invoked as stored.
- **Leftover Codex/OpenCode Mantle providers now migrate on plain `apply`.**
  v6.1.0 only treated Codex `model_provider = "amazon-bedrock"` plus a
  pre-5.6 model ID as legacy. Real v5 configs used
  `model_provider = "bedrock-mantle"` (and OpenCode
  `provider.bedrock-mantle`); those looked foreign, so plain apply refused
  without `--force` and Codex kept POSTing to `bedrock-mantle.*.api.aws`
  (404 on `gpt-5.6-sol` / `gpt-5.5`). Apply now detects Mantle `base_url` /
  `bedrock-mantle` tables — including hybrid v6 model IDs still aimed at
  Mantle — announces the rewrite, writes `amazon-bedrock`, and strips the
  leftover Mantle provider block.

## [6.1.0] - 2026-08-31

### Changed

- **Codex default models now use global inference-profile IDs.** The GPT-5.6
  family (sol/terra/luna) is INFERENCE_PROFILE-only on native Bedrock — the
  base foundation ID (`openai.gpt-5.6-sol`) is listed and ACTIVE but returns
  `400 on-demand throughput isn't supported` when invoked. Juggernaut now
  writes the callable `global.openai.gpt-5.6-*` profile ID as the default
  (verified 2026-08-30). `--model=sol|terra|luna` and raw ID forms
  (`openai.gpt-5.6-sol`, `gpt-5.6-sol`) all normalize to the global profile ID.
  Existing v6 Codex configs with the base ID are still recognized as current
  (not legacy) by the v5→v6 migration detector.

### Fixed

- **v5 (Mantle-era) configs now auto-migrate on plain `apply`.** Upgrading
  from v5 and running `juggernaut apply` no longer requires `--force` when the
  existing `~/.codex/config.toml` or `~/.grok/config.toml` was written by
  Juggernaut v5 (Mantle-era). The apply detects the stale Mantle `base_url` /
  pre-v6 model IDs, announces the migration, backs up the old config, and
  rewrites it to route via `bedrock-runtime`. A genuinely foreign config (one
  Juggernaut did not write) still requires `--force`.
  - Grok: legacy `base_url` pointing at `bedrock-mantle` triggers migration.
  - Codex: legacy `model_provider = "amazon-bedrock"` with a pre-v6 model
    ID (`openai.gpt-5.x`, not `openai.gpt-5.6-*`) triggers migration.
  - After applying, re-run `juggernaut models refresh --source native
    --region <region>` to repopulate the model catalog.
- **Uninstall no longer deletes the shared bearer token other CLIs still
  use.** Uninstalling one CLI (e.g. Claude) now surveys the configs of every
  other Juggernaut-managed provider (user and project scope); if any of them
  still require the shared keychain token, it is retained. The token is only
  deleted when no remaining provider config needs it.
- **Shell profile updates are now concurrency-safe.** Activations hold a
  per-profile lock (`~/.juggernaut/runtime/profile.lock` or the per-profile
  flock equivalent) across the read-modify-write of the user's shell profile,
  so two concurrent `juggernaut apply` invocations can no longer drop each
  other's activation blocks.
- **Same-second config backups are now distinct recovery points.** Config
  backups created within the same second now append a `-N` suffix on
  collision (`settings.json.backup.20260831T120000Z`, `...Z-1`, `...Z-2`)
  instead of overwriting, so every apply retains its own rollback point.
- **Credential fallback file replacement is atomic.** The keychain fallback
  file (`~/.juggernaut/credential-fallback.json`) is now written to a temp
  file and renamed into place, so a crash mid-write can no longer leave a
  partially-written credential file on disk.
- **Config read-modify-write now holds the lock for the whole transaction.**
  `internal/config` locks before the read, not just at the write, so
  concurrent merges no longer interleave.

## [6.0.0] - 2026-08-30

**Major release — consolidated on native Bedrock. Mantle is removed.**

### Breaking Changes

- **Consolidated on native Bedrock; Mantle is removed.** Juggernaut
  previously routed non-Claude CLIs through the Bedrock Mantle
  (OpenAI-compatible) endpoint and used it as a model catalog source.
  v6 drops Mantle entirely: Claude, Codex, OpenCode, and Grok all route
  natively through `bedrock-runtime.{region}.amazonaws.com`, and
  `models refresh` only sources `native`/`foundation`/`profile`
  (`mantle` is gone).
- **v5 configs and catalogs are stale — you must re-apply after upgrading.**
  - `~/.codex/config.toml` and `~/.grok/config.toml` previously pointed at the
    Mantle endpoint; Grok's `base_url` is now
    `https://bedrock-runtime.{region}.amazonaws.com/openai/v1`. Re-applying
    rewrites them.
  - Defaults moved with the consolidation: Codex `gpt-5.5` →
    `openai.gpt-5.6-sol` (sol/terra/luna), Grok `xai.grok-4.3` →
    `xai.grok-4.6`. OpenCode model inventories come from live native
    discovery, so refresh the catalog to get current IDs.
  - Upgrade: `juggernaut models refresh --source native --region <region>`,
    then `juggernaut apply ...` with your usual flags. (Claude's settings were
    already on `bedrock-runtime` — but refresh + re-apply still applies so the
    catalog and any provider blocks line up.)
  - `--mantle`, `--no-mantle`, `--mantle-url` flags no longer exist (they'll
    be rejected as unknown).

### Fixed

- **Corrupt Claude settings degrade instead of block.** A malformed
  `settings.json` no longer blocks activation; launches warn and use the
  runtime fallback instead of failing.
- **Model catalog cache invalidated on SSO account switch.** The
  credential-fingerprint check now clears the catalog when the AWS account
  changes, preventing stale cross-account model data.
- **SSO cache reads contained via `os.Root`.** Cache reads under
  `~/.juggernaut` are confined to the base directory (semgrep security rows
  cleared).
- **Corrupt-fixture / launch-exit fixes.** Launch commands now propagate the
  wrapped CLI's real exit code instead of collapsing to 1, and `apply --auth`
  rejects unknown modes (exactly `iam` or `bedrock-api-key`) before writing
  anything.
- **`uninstall --scope=project` preserves the shared bearer token.**
  Project-scope removal no longer deletes the token when user-scope or
  non-Claude configs remain.
- **PowerShell profiles under redirected Documents accepted.** Activation no
  longer reports a false discovery failure when `$PROFILE` lives under a
  redirected user-profile layout.
- **npm launcher spawn diagnostics.** Spawn failures and signal deaths now
  surface actionable diagnostics; flat-install layouts are accepted by
  `safeResolveBin`.
- **`show` output is deterministic.** Text output uses canonical scope
  ordering, so output is stable across runs.

### Other

- **Go toolchain bumped to 1.26.6** (stdlib vulnerability fixes; `go.mod`
  pins `go 1.26.6`).
- **Docs:** npm README/keywords aligned with v6 native routing; AGENTS.md
  condensed to a tighter single-source reference; repo-root CLAUDE.md trimmed
  to a pointer; Go toolchain version and session/test contracts documented.
- **Test hygiene:** least-privilege fixture permissions and documented
  semgrep annotations across Go and npm fixtures.

## [5.6.2] - 2026-08-10

**Patch release — README polish, CI quality, and dependency updates.**

### Fixed

- **Retired Go Report Card badge removed from README.** The service is gone, so
  the badge no longer resolves; the README now links to the live quality gates
  (CI, Codecov, Codacy) instead.

### Other

- **Docs polish.** README and QUICKSTART first impressions sharpened
  (safety differentiators, project overview), and AGENTS.md/CLAUDE.md now
  document the installed git hooks and the `cmd` test harness conventions.
- **Test hardening.** Coverage raised through provider-parity tests for Codex,
  OpenCode, and Grok, table-driven dry-run collision tests, activation and
  doctor error-path coverage, and an irreducible coverage floor enforced by CI.
- **Dependency updates.** `github/codeql-action` 4.37.3→4.37.6,
  `actions/checkout` 7.0.0→7.0.1, and `actions/download-artifact` 4.3.0→8.0.1.

## [5.6.1] - 2026-08-03

**Patch release — restore Claude Bedrock routing after settings drift.**

### Fixed

- **Claude launch survives `settings.json` drift.** User-scope `apply` now saves
  the generated non-secret launch environment and auth mode at
  `~/.juggernaut/runtime/claude.json`. If a Claude Code update removes the
  Juggernaut block from `settings.json`, the launcher warns and uses this
  fallback instead of silently dropping Bedrock routing. Bearer tokens are
  never stored in this file, `doctor` reports the drift, and Windows
  environment cleanup now matches variable names case-insensitively.
- **Patched text-processing dependency.** `golang.org/x/text` is updated to
  v0.39.0 to resolve CVE-2026-56852; its required `golang.org/x/sync`
  dependency moves to v0.21.0.

## [5.6.0] - 2026-07-26

**Minor release — default Opus model bumped to Claude Opus 5.**

### Changed

- **Default Opus model bumped to Claude Opus 5.** `models.opus` and `ANTHROPIC_DEFAULT_OPUS_MODEL` move from `global.anthropic.claude-opus-4-8` to `global.anthropic.claude-opus-5`, verified live against AWS Bedrock (`ACTIVE` foundation model and `global.`/`us.` inference profiles) and against AWS's Opus 5 model card (1M context, 128K output — the same profile as Opus 4.8). `IsAutoModeCapableModel` and `supportsClaudeCode1M` now recognize Opus 5, matching Claude Code's documented auto-mode requirement of "Sonnet 5, Opus 4.7 or later" on Bedrock. Opus 4.7/4.8 remain fully supported via `--opus-model`.

### Fixed

- **Warn before uninstall silently disables auto mode.** `uninstall` removes managed `permissions.defaultMode` / env, so a prior `--mode=auto` config would re-apply without auto; warn before removal.
- **Codecov uploads use the PyPI CLI path.** Avoids GPG key-import flakes from the native Codecov binary on CI runners.
- **Codacy CI uses a single repository API token for coverage.** No account API token in Actions; Codacy analysis is informational (not a merge/main gate).

### Other

- **CI quality stack brought up to the Fabrica standard.** Windows lint, govulncheck, Trivy, GoReleaser snapshot, tracked git hooks, and trusted Codacy coverage handoff.
- **Docs:** Opus 5 defaults documented; npm package landing page improved.
- **Deps:** CodeQL action and `actions/checkout` bumps.

## [5.5.0] - 2026-07-21

**Minor release — account model discovery, npm docs, and codebase simplification.**

### Added

- **Account model discovery via `models refresh`/`models list`.** `models refresh --region=<region>` explicitly resolves the STS caller account, queries native Bedrock and Mantle `/v1/models` catalogs, and writes an owner-only cache partitioned by account and region at `~/.juggernaut/model-catalog.json`. A non-secret credential fingerprint binds the cache to the resolved account, preventing cross-account reuse. `models list [--cli=<provider>]` shows the cached inventory filtered by provider protocol compatibility. `apply` reads the matching cached account/region without network I/O — deterministic and offline-friendly.

### Changed

- **Shell activation wrappers fall through when `juggernaut` is missing.** Marked profile blocks now check for `juggernaut` on PATH and, if absent, invoke the real CLI binary instead of hard-failing. Re-apply rewrites the entire marked block to the new body.
- **npm README rewritten for v5 multi-CLI.** The npm-published `README.md` now covers all four CLIs (Claude, Codex, OpenCode, Grok), the `models` command, collision detection, and all current flags. Package keywords updated to include `codex`, `opencode`, `grok`, and `mantle`.

### Fixed

- **Go toolchain bumped to 1.26.5 (closes #295).** `go.mod` now requires Go 1.26.5.
- **CI Go version derived from `go.mod` instead of hardcoded.** Build and test jobs read the Go version from `toolchain` in `go.mod`, so CI stays in sync with the module.
- **Codacy config uses repo-relative paths.** `codacy.config.json` paths are relative to the repo root, fixing local analysis on non-CI hosts.

### Other

- **Major codebase simplification.** Multiple refactor passes deduplicated model validation (`ValidateModelList` → `schema`), model ID normalization (`SupportsModel` guards), home dir resolution, `toMap` (single `provider.ToMap`), and `warnf` helper across `cmd/`, `activation/`, and `provider/` packages. Complexity reduced, coverage improved, and structural duplication eliminated.
- **GitHub Actions migrated to node24.** All CI workflows now use Node 24; `setup-node` and `setup-go` bumped to v7.
- **Codacy config migrated to `codacy-analysis-cli` format.** `codacy.config.json` now uses the newer CLI config schema.

## [5.4.0] - 2026-07-16

**Minor release — model governance, foreign-config collision guard, and OSS hardening.**

### Added

- **`juggernaut models check` command.** New maintainer-facing release-preparation command that queries AWS Bedrock's live foundation-model and inference-profile catalogs and reports whether each pinned tier (opus/sonnet/haiku/fable) in bedrock-config.json is still ACTIVE. Exits non-zero if any tier is LEGACY (CI/script-friendly pre-release gate). `--write --set-<tier>=<id>` re-verifies the chosen ID is ACTIVE before pinning it.
- **Fable model ID pinned by default (closes #206).** `models.fable` now defaults to `global.anthropic.claude-fable-5`, verified live against AWS Bedrock's ListFoundationModels/ListInferenceProfiles APIs. `--fable-model` still overrides it.
- **`--available-models`/`--enforce-available-models` flags.** Writes Claude Code's native `availableModels` (ordered array) and `enforceAvailableModels` (bool) keys for picker curation. Documented as personal curation, not tamper-resistant organizational enforcement — real enforcement requires Claude Code's OS-level managed settings.
- **Doctor auto-mode readiness check (closes #205).** `doctor` now reports OK/WARN on auto-mode readiness per scope by inspecting the persisted juggernaut block, silent unless `permissionMode=="auto"` is configured.
- **Foreign-config collision guard ("Juggernaut law").** `apply` now refuses to write into a CLI's config file if any leaf it's about to write already holds a foreign (non-Juggernaut) value, across all providers — bypass with `--force`. A config Juggernaut already owns (re-apply) is unaffected.
- **`doctor --cli` for multi-harness diagnostics.** Doctor accepts `--cli=claude|codex|opencode|grok` (default claude); Claude-only checks (auto-mode, fable, connectivity, legacy artifacts) stay gated on claude.
- **npm install guard on Windows.** Preinstall gate refuses `npm install` while `juggernaut.exe` is running, preventing partial/stale installs.

### Fixed

- **Fable data-retention warning.** Since there is no AWS API to check `provider_data_share` opt-in status, `apply` and `doctor` now both warn whenever Fable is configured, since Anthropic requires the opt-in before Fable calls succeed on Bedrock.
- **Gitleaks false positive on test secret.** Replaced a key-shaped test literal with a non-key-like value to stop tripping the generic-api-key rule.

### Other

- **OSS community docs refreshed.** CONTRIBUTING, PR template, SECURITY.md (with threat model), README/QUICKSTART rewritten for the multi-CLI v5 codebase.
- **Repo hardening.** Updated GitHub settings docs, CodeQL config, Codacy instructions, and required status checks guidance.
- **AGENTS.md synced with CLAUDE.md.**
- **CodeQL action pinned to commit SHA** and bumped 3→4.

## [5.3.4] - 2026-07-06

**Patch release — Codex IAM support, deep merge hardening, and CI quality gates.**

### Added

- **Codex now supports IAM/SSO authentication.** `apply --cli=codex --auth=iam` is accepted and writes the built-in `amazon-bedrock` provider configured for the AWS SDK credential chain instead of a bearer token. The launch wrapper reads the auth mode from the config file's `juggernaut` block at runtime — API key mode injects `AWS_BEARER_TOKEN_BEDROCK`, IAM mode uses the SDK chain directly.

### Fixed

- **Codex uninstall preserves user AWS subkeys.** `OwnedSubKeys` now targets `amazon-bedrock.aws.region` (leaf-level) instead of `amazon-bedrock.aws`, so user `profile` or other settings under `[model_providers.amazon-bedrock.aws]` survive uninstall.
- **Codex uses built-in `amazon-bedrock` provider.** Switched from the custom `bedrock-mantle` provider to Codex's native `amazon-bedrock` provider, which supports both Bedrock API key and IAM/SDK credentials. Backward-compat migration handles configs still using the old `bedrock-mantle` shape.
- **Launch safety hardening on Windows.** `stageLaunchBinary` validates the temp directory and source file before staging, preventing path confusion attacks. Multi-CLI launch paths use pinned filenames and temp directory validation.
- **Deep merge and removal correctness.** Config merge now recurses through nested tables so user data survives apply. Removal targets only Juggernaut-owned sub-keys using dot-notation paths, with type-mismatch guards that error instead of silently dropping data.

### Changed

- **Codecov quality gate raised to 80%.** Both project and patch coverage gates now enforce 80% with zero tolerance, replacing the previous 73% project floor with 1% threshold.
- **Codacy migrated to cloud-only analysis.** Local Codacy Analysis CLI removed; quality checks now run entirely through Codacy's cloud integration.
- **Octocov removed.** Redundant with Codecov for an OSS repo — coverage metrics and Test Analytics are handled by Codecov directly.

### Other

- **CodeQL workflow added.** Explicit scheduled and push/PR workflow analyzing Go, JavaScript/TypeScript, and GitHub Actions via dedicated config.
- **CI action bumps.** `golangci/golangci-lint-action` 9.2.1→9.3.0, `goreleaser/goreleaser-action` 7.2.2→7.2.3.
- **Branch protection updated.** `legacy/v3` marked as protected branch in CLAUDE.md and AGENTS.md.

## [5.3.3] - 2026-07-05

**Patch release — Sonnet 5 default, working auto mode out of the box, and Codex direct-run auth.**

### Added

- **Default model bumped to Claude Sonnet 5 on Bedrock.** `apply` now pins the default/`sonnet` tier to `global.anthropic.claude-sonnet-5` (was Sonnet 4.6), matching Claude Code's first-party default and bringing native 1M context + 128K output to the everyday model. Verified live: listed and ACTIVE in us-east-1/us-east-2/us-west-2, `global.` inference profile active, and a real inference call returned 200 in both us-east-1 and us-west-2. Sonnet 4.6 is not deprecated and stays selectable via `--sonnet-model`.

### Fixed

- **Auto mode now works out of the box.** `apply --mode=auto` writes `CLAUDE_CODE_ENABLE_AUTO_MODE=1` whenever any configured model can use auto mode, instead of gating on the default Sonnet-tier model. Combined with the Sonnet 5 default (which is auto-capable), auto mode appears in Claude Code's Shift+Tab cycle without needing `claude --model opus`. The capability check was also corrected — it now recognizes Claude Sonnet 5 alongside Opus 4.7/4.8 (Sonnet 5 was wrongly excluded), verified against Claude Code's permission-modes docs. The apply message now explains how to reach auto mode, and only warns when no configured model supports it.
- **Sonnet 5's 1M context suffix is applied.** Juggernaut now recognizes Sonnet 5 as a 1M-context model, so it correctly appends Claude Code's `[1m]` accounting suffix (previously dropped for Sonnet 5).
- **Codex works when launched directly (not just through the wrapper).** `codex` run directly failed with "Missing environment variable: AWS_BEARER_TOKEN_BEDROCK" because the config used `env_key`, which only resolves when the launch wrapper injects it. Codex now uses a command-backed auth provider (`[model_providers.bedrock-mantle.auth]` running `juggernaut auth-token --format=token`) that reads the keychain directly and refreshes after a 401 — so it authenticates whether launched via the wrapper or standalone. `juggernaut auth-token` gained a `--format` flag (`json` for Grok, `token` bare for Codex).

## [5.3.2] - 2026-07-04

**Patch release — always route Mantle CLIs to a region that actually serves the model.**

### Fixed

- **Codex/Grok no longer get a config pointing at a region that can't serve the model.** A model is only reachable in the regions where it's available on Bedrock Mantle, and a user's configured (or default) region can't be assumed to serve it. `apply --cli=codex` previously defaulted to `us-west-2`, where the default model `gpt-5.5` isn't served, so Codex was configured against an endpoint that couldn't authenticate. Juggernaut now overrides the region to one that serves the chosen model — whether the region was the global default or passed with `--region` — and prints what it did (e.g. `gpt-5.5: not available in default region us-west-2; using us-east-1 instead`). If the requested region already serves the model, it's kept unchanged. Applies to Codex and Grok, which have verified per-model region data.

## [5.3.1] - 2026-07-04

**Patch release — fix Codex and Grok launching to their own sign-in instead of Bedrock.**

### Fixed

- **Codex no longer prompts for ChatGPT sign-in on Bedrock.** `apply --cli=codex` now writes `requires_openai_auth = false` in the `[model_providers.bedrock-mantle]` block, so Codex skips its OpenAI/ChatGPT login screen and uses the Bedrock bearer token from the `env_key`. Without it, Codex ignored the configured provider and prompted to sign in even with a valid token.
- **Grok no longer prompts for sign-in on Bedrock.** `apply --cli=grok` now configures Grok's `[auth]` block with `auth_provider_command = "juggernaut auth-token"` (and label `Bedrock`) instead of relying on `env_key`, which did not satisfy Grok's session auth and left the interactive login flow active. A new hidden `juggernaut auth-token` command supplies the keychain bearer token to Grok on demand (as JSON with a refresh hint), so Grok authenticates to Bedrock Mantle without a browser login and picks up rotated keys.
- **IAM/SSO is rejected for Mantle-only CLIs.** Codex, OpenCode, and Grok route only through Bedrock Mantle, which requires a bearer token; `apply` now rejects `--auth=iam` for them (and no longer offers it in the prompt) rather than writing a config that can never authenticate.
- **Codex `gpt-oss` models removed.** Current Codex is Responses-API-only and rejects `wire_api = "chat"`, but `gpt-oss` on Mantle speaks only Chat Completions, so Codex could not reach it. `gpt-oss` remains available via OpenCode. Supported Codex models are now `gpt-5.5` and `gpt-5.4`.

## [5.3.0] - 2026-07-04

**Minor release — multi-CLI support.** Juggernaut is no longer Claude-only: it now configures OpenAI Codex, OpenCode, and the official xAI Grok CLI for Amazon Bedrock too, each behind a shared Provider abstraction. Pick your coding agent with `--cli`; the blocks coexist and the Bedrock bearer token is shared across all of them.

### Added

- **OpenAI Codex on Bedrock (`--cli=codex`).** Configures `~/.codex/config.toml` with a `[model_providers.bedrock-mantle]` block routed through Bedrock Mantle. Base path and wire API are per-model (live-verified): `gpt-5.5`/`gpt-5.4` use `/openai/v1` + the Responses API, `gpt-oss-120b`/`gpt-oss-20b` use `/v1` + Chat Completions. Select with `--model` (default `gpt-5.5`); installs a `codex()` shell wrapper delegating to `juggernaut launch codex`.
- **OpenCode on Bedrock (`--cli=opencode`).** Configures `~/.config/opencode/opencode.json` with a custom `@ai-sdk/openai-compatible` provider pointing at Mantle. OpenCode is model-agnostic, so Juggernaut ships a curated tier of verified Mantle models (gpt-oss-120b/20b, GLM-4.7/5, Kimi K2.5, DeepSeek V3.2, Qwen3-Coder, Grok 4.3) and passes any other `--model` through verbatim with an "unverified" heads-up.
- **Official xAI Grok CLI on Bedrock (`--cli=grok`).** Configures `~/.grok/config.toml` with a `[model.bedrock-grok]` block for `xai.grok-4.3` via Mantle (`/openai/v1`, Chat Completions, 1M context) and sets it as the default model. User-scoped only.
- **`--cli` flag on `apply` and `uninstall`, and `launch <cli>`.** Selects the coding CLI to configure (default `claude`). Each CLI gets its own config file and its own marked shell-activation block, so multiple CLIs coexist in one profile. The Bedrock bearer token is shared — `uninstall --cli=codex|opencode|grok` never removes it (only `uninstall --cli=claude` does).

### Fixed

- **Nested-config data loss across all config-file CLIs.** `apply`/`uninstall` for CLIs whose config nests provider tables (`[model.*]`, `[model_providers.*]`, `provider.*`) previously replaced or deleted the whole table, which would wipe a user's own sibling entries. Providers now declare the exact sub-keys Juggernaut owns, and merges/removals touch only those — a user's other model profiles and providers survive. (Claude is unaffected; its output is byte-identical.)
- **Silent data loss on type-mismatched deep-merge keys.** If a config-file CLI's nested key unexpectedly held a scalar instead of a table, apply silently discarded the user's value and uninstall silently skipped removal. Both now stop with an actionable error naming the file and key, leaving the config untouched.
- **`apply --cli=codex` re-prompted for auth even when already configured.** Re-apply detection was hardcoded to Claude's `~/.claude/settings.json`; it now checks the resolved provider's own config, so an existing Codex/OpenCode/Grok setup is recognized and the interactive prompt is skipped. A plain (non-Juggernaut) config is still correctly treated as first-time so the auth prompt isn't skipped.

## [5.2.9] - 2026-07-02

**Patch release — warn about Mantle routing tradeoffs on apply.**

### Fixed

- **`apply` now warns when Mantle routing is enabled.** Turning on Mantle (`--mantle` / `--mantle-url`) silently dropped features that native Bedrock (`bedrock-runtime`) provides, with no indication to the user. `apply` now prints an actionable heads-up: prompt caching is unavailable on Mantle (so large repeated context is re-read every turn, costing more and adding latency), and only current-generation Claude models are reachable via Mantle (Sonnet 5, Opus 4.7/4.8, Haiku 4.5, Fable 5) while older models stay on `bedrock-runtime`.

- **The Mantle warning also appears on `apply --dry-run`.** The dry-run path returned before the warning fired, so users previewing an apply — the ones most likely to want the tradeoff called out before committing — never saw it. The warning is now emitted in the dry-run preview too.

## [5.2.8] - 2026-07-01

**Patch release — fix shell-profile data loss, dry-run side effects, and GovCloud model handling.**

### Fixed

- **Shell-profile content is no longer lost after an orphaned activation marker.** If a shell profile contained a `# BEGIN: Juggernaut Claude Activation` marker with no matching `# END:` (from a crash mid-write, a truncated block, or manual editing), `apply` and `uninstall` silently deleted every line from that marker to end of file. Block removal now uses matched begin/end spans, so an orphaned marker and all content after it are preserved.

- **`apply --dry-run` no longer prompts for a Bedrock API key.** With `--auth=bedrock-api-key` and no `--bedrock-key` or stored credential, a dry-run would block on an interactive key-entry prompt — violating the no-side-effects contract. Dry-run now skips credential resolution entirely.

- **Externally-set permission mode survives re-apply.** A permission mode enabled outside Juggernaut (e.g. Claude Code's Shift+Tab, which writes the native `permissions.defaultMode` without touching Juggernaut's metadata) was wiped by a routine `apply` that omitted `--mode` — silently disabling auto mode. Re-apply now adopts an existing native `defaultMode` when `--mode` is not supplied.

- **GovCloud model IDs are normalized consistently.** The `us-gov.` cross-region inference prefix was stripped for auto-mode detection but not for Mantle routing or 1M-context detection, so a `us-gov.`-prefixed model override behaved inconsistently. All model-ID normalization now shares one prefix list.

- **`--no-opusplan` and `--skip-preflight` are honest.** `--no-opusplan` now errors when combined with `--opusplan` (mirroring `--no-mantle`) instead of being silently ignored; `--skip-preflight`, which never gated any check, is now a hidden no-op kept for script compatibility.

### Other

- **Substantially expanded test coverage** across activation artifact recovery, path containment, credential parsing, API-key expiry, and doctor diagnostics — hardening the safety-critical launcher-resolution and settings-merge paths against regressions.

## [5.2.7] - 2026-06-29

**Patch release — restore fully automatic GitHub releases and harden the release pipeline.**

### Fixed

- **GitHub releases publish automatically on tag push.** GoReleaser was left at `draft: true` since #212, uploading assets to unpublished drafts while npm still published — every release required manual `gh release edit --draft=false`. Restored `draft: false` so a tag push fully publishes the GitHub release with no manual step.

- **Release pipeline hardening.** CI now fails if `.goreleaser.yml` sets `draft: true`, and `release.yml` verifies the GitHub release is published with assets before npm publish — so a draft-only GoReleaser config cannot silently ship npm while GitHub releases stay hidden.

## [5.2.6] - 2026-06-28

**Patch release — clean npm install output: drop the redundant `preinstall` script.**

### Removed

- **Removed the npm `preinstall` script.** It was a best-effort, Windows-only
  heads-up that ran a `tasklist` probe and no-opped on every other platform.
  npm 11 refuses to run install scripts by default and prints a loud
  `allow-scripts` warning for every package that declares one — and its
  suggested remediation command (`npm install -g --allow-scripts=<pkg>`)
  drops the package name, so users who follow it hit a confusing
  `ENOENT ... package.json` error against their current directory. The
  preinstall check was self-admittedly unreliable (npm runs `preinstall`
  after extracting packages) and fully redundant with the runtime
  version-skew guard in `index.js`, which still refuses to launch a
  partially-updated install with an actionable message. Net effect: a clean
  install with no scary warnings, and no loss of partial-install protection.

## [5.2.5] - 2026-06-28

**Patch release — npm install integrity: fail loud on a partial install instead of running a stale binary.**

### Fixed

- **Partial npm installs no longer run a stale binary silently.** On Windows,
  running `npm install -g juggernaut-bedrock` while a `claude` session held the
  binary open could leave a partially-updated install, after which the launcher
  could exec an older binary and fail with a misleading "bedrock API key not
  found in keychain" — a problem repeatedly misattributed to the API key. The
  launcher now compares its own version against the version of the binary it is
  about to run and refuses to launch a version-skewed (partial) install,
  printing an actionable "close your sessions and reinstall" message. A
  best-effort Windows `preinstall` check also warns up front when a running
  session is detected. (npm runs `preinstall` after extracting packages, so the
  runtime version-skew guard — not the preinstall check — is the reliable net.)

- **Hardened npm package-path resolution.** `resolvePkgDir` now validates the
  package name against an allowlist before building any filesystem path, so its
  path construction is self-defending rather than relying on a caller's check.

## [5.2.4] - 2026-06-27

**Patch release — credential hardening for Bedrock API keys (follow-up to 5.2.3).**

### Added

- **Short-term API key expiry awareness.** Short-term Bedrock API keys embed a
  SigV4 validity window and expire in ≤12h. `doctor` now reports the expiry (and
  warns when expired or expiring within the hour), and `launch` prints a
  non-fatal warning when injecting an expired key, with guidance to regenerate
  and re-`apply`. Long-term keys carry no expiry and are unaffected. (Juggernaut
  cannot auto-refresh short-term keys — it holds no AWS credentials.)

### Changed

- **Windows file fallback is now encrypted (DPAPI).** Keys that exceed the
  Windows Credential Manager size limit (e.g. ~5 KB short-term keys) are stored
  in a file fallback. That file was previously plaintext (owner-only perms); it
  is now encrypted with Windows DPAPI (`CryptProtectData`, scoped to the current
  user) in a new `-v2` envelope. Existing `-v1` plaintext files remain readable
  and migrate to `-v2` on the next write. Non-Windows behavior is unchanged.

### Fixed

- **Keychain backend errors are no longer swallowed.** `GetWithFallback`
  previously converted any keychain read error to an empty result, so a broken
  backend looked identical to "no credential stored". Real backend failures now
  surface so `launch`/`doctor` can report them distinctly (a missing credential
  still returns empty, not an error).

## [5.2.3] - 2026-06-27

**Patch release — fixes a launch-time credential read bug that broke short-term Bedrock API keys on Windows.**

### Fixed

- **`launch` now reads the file fallback, not just the keychain.** v5.2.2 added a file-based credential fallback for keys that exceed the Windows Credential Manager size limit, but the `launch` command still read credentials from the keychain only. Short-term Bedrock API keys (~5 KB, from the AWS token generator) exceed the 2560-byte Windows keychain limit, so they were stored in the file fallback and then reported as "bedrock API key not found in keychain" at launch. `launch` now resolves credentials via the same keychain-then-file fallback path used elsewhere, so both short-term and long-term keys work on Windows.

## [5.2.2] - 2026-06-27

**Patch release.** Adds a file fallback for API keys that exceed the Windows keychain size limit, and overhauls the CI pipeline with golangci-lint, gosec, and Codacy integration.

### Fixed

- **Windows keychain size limit.** API keys that exceed the Windows Credential Manager size limit now fall back to file-based storage via the keychain's file fallback, preventing credential storage failures on long Bedrock API keys.
- **Stale keychain on file fallback.** When falling back to file storage, stale keychain entries are now cleared and `DeleteWithFallback` correctly returns errors.

### Changed

- **CI pipeline overhaul.** Added golangci-lint, gosec (pinned v2.27.1), and Codacy local analysis to the CI pipeline. Coverage checks are now portable (no `grep -oP`, no `bc` dependency).
- **Go module hygiene.** Removed `golangci-lint` and `gosec` as direct `go.mod` dependencies (they are dev tools, not library deps). Bumped to Go 1.26.4 to resolve Trivy stdlib CVE findings.
- **Codacy configuration.** Added Codacy tools-configs, excluded Go stdlib from Trivy scans, and added targeted exclusions for opengrep false positives on `0o700` in test files.

### Other

- **Git hooks.** Added `scripts/setup-hooks.ps1` and `scripts/setup-hooks.sh` for pre-commit hook installation.
- **Release workflow.** GoReleaser now includes checksums and proper platform sub-packages.

## [5.2.1] - 2026-06-27

**Patch release.** Fixes PowerShell profile discovery on Windows so activation blocks are written to the correct profile paths.

### Fixed

- **PowerShell profile discovery on Windows.** `juggernaut apply` now discovers PowerShell profile paths dynamically at runtime using PowerShell's `$PROFILE` variables instead of hardcoded paths, ensuring activation blocks are written to the correct profile regardless of profile location or OneDrive redirects.

## [5.2.0] - 2026-06-26

**Minor release.** Extends Bedrock parity with new Claude Code features (Fable aliases, native fallback chains, flexible effort levels) and improves auto mode + telemetry controls for Bedrock users.

### Added

- **Fable alias support.** `juggernaut apply` now supports `--fable-model`; when a Fable model ID is configured, Juggernaut writes `ANTHROPIC_DEFAULT_FABLE_MODEL`, Fable companion metadata, and Fable model override aliases.
- **Native fallback chain.** Added `--fallback-model=a,b` to write Claude Code's native `fallbackModel` array and remove it cleanly on uninstall.
- **Effort defaults.** `--effort=auto` is now accepted through `CLAUDE_CODE_EFFORT_LEVEL` without emitting an invalid persisted `effortLevel` value; `ultracode` is intentionally rejected because Claude Code treats it as a separate session setting, not an effort level.

### Changed

- **Auto mode on Bedrock.** `apply --mode=auto` now warns (unless the active model is an Opus 4.7/4.8) that auto mode is only offered by Claude Code (v2.1.158+) in the Shift+Tab cycle for Opus models under Bedrock. Added `schema.IsAutoModeCapableModel` / `Block.AutoModeUsable()` plus tests and guidance to switch models.
- **Nonessential traffic suppression.** Emits the documented aggregate `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` by default (covers autoupdater, feedback, errors, telemetry). Previous no-op or stale individual vars are superseded.

## [5.1.6] - 2026-06-26

**Patch release.** Fixes doctor connectivity check that was stripping the `global.` prefix from inference profile model IDs, causing false HTTP 400 failures.

### Fixed

- **Doctor connectivity check.** `stripRegionPrefix` in the Bedrock connectivity diagnostic now preserves the `global.` prefix on model IDs. Global inference profile IDs (e.g., `global.anthropic.claude-haiku-4-5-20251001-v1:0`) are valid for cross-region invocation and must not be stripped — the previous behavior produced raw model IDs that Bedrock rejects with HTTP 400 because on-demand invocation isn't supported for those base models.

### Added

- **Connectivity test coverage.** `internal/bedrock/connectivity_test.go` adds comprehensive tests for `stripRegionPrefix`, `ConnectivityResult`, `formatResponseError`, `containsAuthError`, `contains`, and the real-network connectivity functions. Includes a regression test that loads `bedrock-config.json` at test time to verify all configured model IDs survive `stripRegionPrefix` unchanged.

## [5.1.5] - 2026-06-25

**Patch release.** Restores the Bedrock API key env var for Claude Code v2.1.191+ and adds connectivity diagnostics.

### Fixed

- **`AWS_BEARER_TOKEN_BEDROCK` env var restored.** The Bedrock API key auth path now writes `AWS_BEARER_TOKEN_BEDROCK` into the Juggernaut block's env section alongside `ANTHROPIC_API_KEY`, ensuring both the legacy and current Claude Code versions can read the token. This fixes authentication failures on Claude Code v2.1.191+ where only `ANTHROPIC_API_KEY` was written.
- **Windows credential prompt.** `juggernaut apply` now uses `huh`'s `EchoModeNone` for the credential prompt on Windows, preventing the prompt from echoing characters in Windows Terminal.

### Added

- **Bedrock connectivity check.** `juggernaut doctor` now includes a Bedrock connectivity diagnostic that validates the configured auth mode can reach the Bedrock API before reporting credentials as healthy.

### Other

- **Codacy instructions.** Removed hardcoded repo/org/provider from Codacy setup instructions for repo-agnostic applicability.

## [5.1.4] - 2026-06-26

**Patch release.** Fixes Windows console input buffer corruption between `huh` forms.

### Fixed

- **Windows console input buffer.** `juggernaut apply` now flushes the Windows console input buffer before each `huh` form, preventing stale events from the first form from corrupting the credential prompt on PowerShell. A warning is logged to stderr if the flush fails.
- **`go.mod` indirect annotations.** `github.com/charmbracelet/x/windows` and `golang.org/x/sys` are directly imported — removed stale `// indirect` markers.

### Other

- **Smoke test.** Added no-panic test for `flushConsoleInput()` on Windows.

## [5.1.3] - 2026-06-25

**Patch release.** Reverts the broken storage backend system and fixes the Bedrock API key env var.

### Fixed

- **Reverted `--storage` flag.** The `--storage` flag was accepted but ignored — all credential operations hardcoded the OS keychain regardless of the selected backend. The flag, the `Storage` schema field, and all associated dead code (`ClearOthers`, `MigrateInto`, DPAPI/profile backends, v3 detect, legacy shim detection) have been removed. Credential storage is now honest: always the OS keychain.
- **`Launch()` uses `ANTHROPIC_API_KEY` instead of `AWS_BEARER_TOKEN_BEDROCK`.** Claude Code v2.1.191+ no longer reads `AWS_BEARER_TOKEN_BEDROCK`. Binary inspection confirms it reads `ANTHROPIC_API_KEY`. This fixes the "API error · Retrying" authentication failure when using bedrock-api-key auth mode.

### Other

- **CI:** bump `actions/checkout` from 6.0.3 to 7.0.0.

## [5.0.4] - 2026-06-19

**Patch release.** Fixes Claude Code's local 1M context-window signaling for pinned Bedrock models.

### Fixed

- **1M context accounting.** Juggernaut now appends Claude Code's `[1m]` suffix to pinned Opus and Sonnet model environment variables by default, so Claude Code uses the correct 1M context window locally while stripping the suffix before Bedrock calls.
- **`--no-1m-context`.** The opt-out flag now writes `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` and keeps pinned Opus and Sonnet model IDs suffix-free.

## [5.0.3] - 2026-06-19

**Patch release.** Refreshes upgrade documentation for the v5 npm-only flow.

### Changed

- **Windows v3 API-key upgrades.** Documents the direct v3-to-v5 npm upgrade path and the one-time DPAPI bridge for users who need to preserve an old Windows installer-stored Bedrock API key.
- **Effort defaults.** Updates README and npm package docs to show `high` as the v5 default effort level.

## [5.0.2] - 2026-06-19

**Patch release.** Fixes Windows upgrades when existing Claude settings were saved with a UTF-8 byte-order mark.

### Fixed

- **BOM-prefixed Claude settings.** `juggernaut apply` and `juggernaut doctor` now tolerate `settings.json` files that start with a UTF-8 BOM, preserving existing settings and rewriting the file as plain UTF-8 on the next successful apply.

## [5.0.1] - 2026-06-18

**Patch release.** Fixes Bedrock model routing and effort defaults for the v5 activation flow.

### Fixed

- **Mantle is opt-in.** `juggernaut apply` no longer enables Mantle by default. Standard Bedrock now preserves `global.*` inference profile IDs so Claude Code invokes profiles such as `global.anthropic.claude-sonnet-4-6` instead of failing on raw `anthropic.*` base model IDs. Use `--mantle` to opt into Mantle routing.
- **Claude Code model picker routing.** Native `modelOverrides` now include Claude Code's version keys such as `claude-sonnet-4-6` and `claude-opus-4-8`, plus the Bedrock raw IDs Claude Code may save from `/model`, so picker changes continue to route through Bedrock inference profiles.
- **Effort display alignment.** Default effort is now `high`, matching Sonnet 4.6's supported levels. `max` remains supported through `CLAUDE_CODE_EFFORT_LEVEL` but is not written to the native `effortLevel` setting, which Claude Code treats as non-`max`.
- **Sonnet capabilities.** Sonnet 4.6 now declares `max_effort` capability and does not advertise unsupported `xhigh` behavior.

## [5.0.0] - 2026-06-18

**Major release.** Juggernaut is now npm-only and no longer installs, replaces, or owns any `claude` binary. Anthropic's installer owns Claude Code; Juggernaut owns Bedrock settings, credentials, and shell activation.

### Changed

- **npm-only install.** `scripts/install.sh` and `scripts/install.ps1` are now deprecation stubs that point users to `curl -fsSL https://claude.ai/install.sh | bash` and `npm install -g juggernaut-bedrock`.
- **Shell activation replaces file shims.** `juggernaut apply` writes marked shell profile blocks that define `claude` as a function delegating to `juggernaut launch -- "$@"`.
- **Hidden launch command.** `juggernaut launch` injects Bedrock runtime environment, reads the Bedrock API key from the keychain when settings require it, resolves the real Anthropic `claude` binary while avoiding Juggernaut recursion, and forwards the original arguments.
- **Doctor diagnostics.** `doctor` now separately reports settings, keychain, shell activation, real Claude Code binary resolution, and legacy v4.2.6 artifacts.

### Removed

- **Launcher shims.** Juggernaut no longer creates `~/.local/bin/claude`, `claude.cmd`, `juggernaut-claude`, or symlink-based launchers.
- **v3 migration.** The `migrate` command, v3 auto-migration on `apply`, and v3 migration internals were removed.

### Fixed

- **v4.2.6 recovery.** `apply` and `uninstall --full` restore `~/.local/bin/claude.juggernaut-original` only when `claude` is missing, remove only positively identified Juggernaut shims, and leave unknown `claude` files untouched.

## [4.2.6] - 2026-06-17

**Patch release.** Fixes stale credential cleanup and adds diagnostics for the launch path and poisoned settings that can keep Claude retrying after a fresh Bedrock API key is installed.

### Fixed

- **Stale credential cleanup.** `apply` now removes legacy v3 credential files after storing a new Bedrock API key, so old profile or DPAPI artifacts do not linger beside the refreshed keychain entry.
- **Launcher-path diagnostics.** `doctor` now warns when `claude` resolves to something other than Juggernaut’s shim and checks both user and project settings scopes.
- **Poisoned model state.** `doctor` now flags top-level `model = "opusplan"` in settings, which can drive repeated Bedrock retries until `apply` rewrites the config.

### Other

- **Launcher path helper.** Added a shared shim-path helper so launcher install, uninstall, and presence checks use the same platform-specific path logic.

## [4.2.5] - 2026-06-17

**Patch release.** Tightens the npm wrapper and Codacy config after the 4.2.4 release, resolving the command-injection finding and keeping PMD/ESLint behavior aligned with the repo.

### Fixed

- **npm wrapper command execution.** Hardened `npm/index.js` so the wrapper resolves the target binary safely and no longer leaves a command-injection path that Codacy can flag as critical.
- **Binary resolution path.** Resolved the npm launcher target to a real absolute path before spawning it, which keeps the published wrapper behavior stable and removes the brittle path construction.
- **Codacy/npm lint alignment.** Excluded `npm/` from the root ESLint engine and corrected `nosemgrep` rule IDs so the repo’s suppressions match the scanner rules Codacy actually applies.

### Other

- **PMD ruleset tracked.** Added `.codacy/tools-configs/ruleset.xml` to source control so the repo’s PMD scan uses the same config locally and in CI.

## [4.2.4] - 2026-06-15

**Patch release.** Fixes Claude Code failing to connect when Mantle is enabled — `global.` cross-region inference prefixes are now stripped from model IDs when Mantle routing is active.

### Fixed

- **Mantle + global model IDs incompatible.** Mantle routes using `anthropic.*` model IDs; `global.anthropic.*` cross-region inference profiles are not valid Mantle targets. When Mantle is enabled (the default), Juggernaut now strips the `global.` prefix so model IDs are in the correct format. Without Mantle (`--no-mantle`), the prefix is preserved for standard Bedrock cross-region inference.

---

## [4.2.3] - 2026-06-15

**Patch release.** Fixes the npm binary not found error on global installs — sub-packages are now resolved via `require.resolve` instead of a hardcoded path that only exists in the repo.

### Fixed

- **npm binary not found on global install.** `npm install -g juggernaut-bedrock` installed sub-packages as siblings in `node_modules/`, but the code looked for them inside the main package's `packages/` subdirectory. Now uses `require.resolve(pkgName + "/package.json")` to find the installed sub-package regardless of where npm places it, with a fallback to `packages/` for local development.

---

## [4.2.2] - 2026-06-15

**Patch release.** Fixes the missing shebang in the npm package binary and resolves all Codacy findings across the npm package and CI pipeline.

### Fixed

- **npm binary missing shebang.** `npm/index.js` was missing `#!/usr/bin/env node`, causing the installed `juggernaut` command to fail with a shell syntax error on Linux and macOS.
- **Path traversal validation.** `getBinaryPath` now validates the resolved package name against a fixed allowlist before constructing the binary path.
- **`migrate_test.go` file permissions.** Two `os.MkdirAll` calls in tests used bare `0o700`; replaced with `safepath.MkdirAll` for consistency.

### Other

- **Trivy upgraded to 0.71.0.** Bumps the pinned Trivy version in `.codacy/codacy.yaml` from 0.70.0 to 0.71.0 (safe; March 2026 supply chain compromise only affected 0.69.4–0.69.6).
- **codacy-cli pinned to 1.0.0-main.380.** Updates the CI workflow pin from the April 14 build to the June 11 build.
- **npm package code quality.** Rewrote `npm/index.js` and `npm/index.test.js` to conform to Codacy ESLint rules: replaced ES2015+ syntax with ES5-compatible equivalents, added JSDoc annotations, and updated `engines` to `>=20.0.0`.

---

## [4.2.1] - 2026-06-14

**Patch release.** Fixes the release workflow — GoReleaser v2.16.0 does not support the `after` top-level key; binary copy moved into the release workflow as an explicit shell step.

### Fixed

- **GoReleaser `after` hook removed.** `after.hooks` is not a valid key in GoReleaser v2.16.0, causing releases to fail at the YAML parse stage. The platform binary copy (`scripts/copy-npm-binaries.sh`) is now run as an explicit workflow step between GoReleaser and npm publish.

---

## [4.2.0] - 2026-06-14

**Feature release.** Eliminates the `--allow-scripts` friction for npm 9+ users by shipping platform-specific binaries directly inside optional sub-packages — no postinstall script, no download at install time.

### New Features

- **Platform sub-packages.** Five new optional packages (`juggernaut-bedrock-linux-x64`, `-linux-arm64`, `-darwin-x64`, `-darwin-arm64`, `-win32-x64`) each ship the pre-built binary directly. npm installs only the matching one based on OS/arch. No scripts, no downloads, no `--allow-scripts` flag needed.
- **`index.js` binary resolver.** Replaces `install.js`: resolves the binary from the installed sub-package and execs it directly. Prints a clear, actionable error on unsupported platforms or missing binaries.

### Fixed

- **npm 9+ silent install failure.** `npm install -g juggernaut-bedrock` previously succeeded silently but left no working binary on npm 9+ because postinstall scripts are blocked by default. Now works with a plain `npm install -g juggernaut-bedrock`.
- **Main package tarball bloat.** `packages/` subdirectories and `index.test.js` were accidentally included in the main package tarball. Added `.npmignore` to exclude them.
- **repository.url format.** Package `repository.url` fields now use the canonical `git+https://` format to suppress npm auto-correct warnings on publish.

### Other

- **`install.js` deleted.** The 200-line postinstall downloader is no longer needed.
- **GoReleaser `after` hooks.** Copies each compiled binary into its sub-package `bin/` directory after build so the release workflow can publish all packages in one job.

---

## [4.1.0] - 2026-06-14

**Feature release.** Brings Claude Code feature parity for Bedrock users — Opus 4.8, agentic permission modes, effort level parity, and a reliable v3→v4 migration path for all credential storage backends.

### New Features

- **Claude Opus 4.8.** Default Opus model updated to `global.anthropic.claude-opus-4-8` (1M context, 128K output, adaptive thinking only). Opus 4.7 remains usable via `--opus-model`.
- **Permission modes (`--mode`).** Sets `permissions.defaultMode` in settings.json. Supported values: `default`, `acceptEdits`, `plan`, `auto`, `dontAsk`, `bypassPermissions`. When `auto` is set, Juggernaut also writes `CLAUDE_CODE_ENABLE_AUTO_MODE=1` — required on Bedrock for auto mode to activate.
- **Always-thinking (`--always-thinking`).** Writes `alwaysThinkingEnabled: true` as a native settings.json key, enabling extended thinking by default for all sessions.
- **Service tier (`--service-tier`).** Sets `ANTHROPIC_BEDROCK_SERVICE_TIER` (values: `default`, `flex`, `priority`) for provisioned throughput users.
- **Native settings.json keys.** `effortLevel`, `skipWebFetchPreflight`, `permissions`, and `modelOverrides` are now written as top-level settings.json keys (in addition to env vars), matching the Claude Code settings schema. All are removed cleanly on uninstall.
- **Effort level `max`.** All five effort levels (`low`, `medium`, `high`, `xhigh`, `max`) are now fully supported and documented.

### Fixed

- **Keychain re-prompt after migration.** `juggernaut apply` no longer re-prompts for the API key if the token was already transferred to the keychain during v3→v4 migration.
- **Keychain error handling.** A keychain backend failure no longer causes a hard error when `--preserve-key` is not set; the command falls through to an interactive prompt instead.
- **v3 profile token migration.** v3 users on Linux who used `--storage=profile` (token stored at `~/.config/juggernaut/bearer-token`) had their credentials silently lost on upgrade. The migration now reads and transfers profile-stored tokens correctly.
- **v3 DPAPI migration.** Windows users with DPAPI-stored tokens now receive a clear re-entry message instead of silent failure.
- **permissions deep-merge.** Juggernaut previously replaced the entire `permissions` object, silently wiping user-defined `allow`/`deny`/`ask` rules on every apply. Now only `permissions.defaultMode` is managed; all other user rules are preserved.
- **Permission mode preservation on re-apply.** Running `juggernaut apply` without `--mode` on an existing block now preserves the previously-set permission mode.
- **modelOverrides top-level key.** `modelOverrides` was stored inside the `juggernaut` block but not written as a top-level native key — Claude Code reads the top-level key. Fixed.
- **npm installer path hardening.** Resolves Codacy path-traversal findings in `npm/install.js` with explicit path containment checks.

### Verification

- 30+ new tests covering permission modes, effort levels, native key lifecycle, v3 migration storage backends, and uninstall/re-apply cycles.

---

## [4.0.4] - 2026-06-13

**Patch release.** Drops npm archive dependencies and ships tar.gz release artifacts on all platforms.

### Changed

- **npm installer.** Removes `tar` and `adm-zip` dependencies; extracts release archives with the system `tar` command and a PowerShell fallback for legacy Windows `.zip` assets.
- **Release artifacts.** GoReleaser now publishes `.tar.gz` on all platforms, including Windows.

### Fixed

- **PowerShell installer.** Picks archive format from `checksums.txt` so pinned installs of pre-v4.0.4 releases still download the Windows `.zip` asset.
- **Codacy local analysis.** Restores ESLint coverage and skips opengrep path-traversal false positives on the npm installer via `.semgrepignore`.

### Other

- **Refactor.** Drop npm archive deps ([#148](https://github.com/jpvelasco/juggernaut/pull/148)).

---

## [4.0.3] - 2026-06-13

**Patch release.** Brings Go Report Card to 100% on the v4 module path and updates CI tooling.

### Fixed

- **Go Report Card quality.** Normalize Go sources to LF via `.gitattributes`, fix missing final newlines, and reduce cyclomatic complexity in `apply`/`uninstall` so all GRC checks pass.
- **Go Report Card badge.** Point the README badge at `github.com/jpvelasco/juggernaut/v4` so the report resolves the correct module.

### Other

- **CI.** Bump `golangci/golangci-lint-action` to latest v9 SHA ([#146](https://github.com/jpvelasco/juggernaut/pull/146)).

---

## [4.0.2] - 2026-06-13

**Patch release.** Fixes Go module path for v4 semver tags so the module is indexable on `proxy.golang.org` and Go Report Card works.

### Fixed

- **Go module path.** Declares `github.com/jpvelasco/juggernaut/v4` in `go.mod` and updates all internal imports — required for v4.x tags per Go module versioning rules.

---

## [4.0.1] - 2026-06-13

**Patch release.** Security hardening for the Go binary and npm installer, Codacy cleanup, and dependency/CI updates since v4.0.0.

### Fixed

- **npm installer hardening.** Downloads release artifacts to memory with GitHub host allowlisting; extracts archives via buffer APIs to avoid path traversal; ships `npm/bin` in the package; tightens installed binary permissions to `0o700`.
- **Go path handling and process execution.** Adds `internal/safepath` for path containment checks; migrate and config code use safepath instead of raw `os` calls; launcher resolves `claude` via `exec.LookPath` after scrubbing the shim from PATH; renames keychain account to `bedrock-credential` with legacy `api-key` fallback.
- **Codacy false positives and local parity.** Centralizes auth mode strings in `internal/authmode`; hardens settings/profile paths via safepath; adds local Codacy parity workflow; satisfies PSScriptAnalyzer in the Codacy CI job.
- **Security scan hygiene.** Pins npm deps to exact versions (`tar` 7.5.16, `adm-zip` 0.5.17); bumps Go to 1.26.4; tightens file permissions (`0o700` dirs, `0o600` files); suppresses intentional false-positive findings with targeted `nolint` and ESLint exclusions.
- **CI alignment.** Aligns CI `go-version` with `go.mod`; suppresses `os.Setenv` errcheck false positive.

### Documentation

- **README rewrite for v4.** Documents npm/curl/PowerShell install paths and the Go binary workflow.
- **CLAUDE.md.** Adds single-test commands, helpers pattern, Codacy, and CI/release notes.

### Other

- Upgrades to Go 1.26 stable and applies modern Go idioms (`slices.Contains`, `maps.Copy`, etc.).
- Bumps GitHub Actions: `checkout` 4→6, `setup-go` 5→6, `setup-node` 4→6, `golangci-lint-action` 6→9, `goreleaser-action` 6→7.
- Repo cleanup: removes planning artifacts, updates docs for v4, fixes release workflow.

---

## [4.0.0] - 2026-06-05

**Major release.** Full rewrite from bash/PowerShell to a single cross-platform Go binary with npm distribution.

### Changed
- Full rewrite from bash/PowerShell to Go — single cross-platform binary, no shell dependencies
- Launcher is now a symlink (Unix) or `.cmd` shim (Windows) — no shell profile modification required
- Keychain handled via go-keyring — no platform-specific shell commands or jq required
- `jq` is no longer a dependency

### Added
- `juggernaut migrate` — explicit v3→v4 migration command with `--dry-run` support
- Automatic migration detection on first run of any command when v3 config is found
- Interactive first-run prompts via `charmbracelet/huh` when `apply` is run without flags
- `--json` flag on `show`, `doctor`, and `version` for machine-readable output
- npm distribution: `npm install -g juggernaut-bedrock`
- GoReleaser: pre-built binaries for linux/darwin/windows × amd64/arm64

### Removed
- Bash and PowerShell source scripts (preserved on `legacy/v3` branch, pinned at v3.2.3)

### Migration
Upgrade from v3.2.3: install the v4 binary, then run `juggernaut migrate` or simply `juggernaut apply`.
Pre-v3.2.3 installations must upgrade to v3.2.3 first before migrating to v4.

---

## [3.2.3] - 2026-05-15

**Patch release.** Launcher resilience fix.

### Fixed

- **Launcher now exports `CLAUDE_CODE_USE_BEDROCK=1`** (bash/zsh/fish/PowerShell). Bedrock routing survives `claude update` wiping `settings.json`.
- **Doctor drift detection.** Reports when the juggernaut block is missing from `settings.json` but credentials still exist, with a re-apply hint.

## [3.2.2] - 2026-05-11

**Enhancement release.** Installer now performs a non-destructive light update when upgrading from v3.2.0 or later, preserving credentials and `~/.claude/settings.json`.

### New Features

- **Version Gate Policy.** `install.sh` / `install.ps1` detect the currently installed version (from `$INSTALL_DIR/VERSION`) before acting. Upgrades from `>= MIN_SUPPORTED_VERSION` (`3.2.0`) skip the profile-block strip, `settings.json` `juggernaut` key removal, keychain entry deletion, and profile-token deletion. Fresh installs and upgrades from older versions keep the full destructive wipe.
- **`--force-wipe` / `-ForceWipe`.** Escape hatch to force the legacy full-wipe behavior on any eligible version — useful for recovery or debugging.
- **Pre-wipe summary expanded.** Installer now prints the detected installed version, the minimum version for a light update, the chosen mode, and the reason.
- **Post-install message respects mode.** Light-update runs print "Credentials and settings preserved; no re-apply needed." Full-wipe runs keep the existing "Configure Juggernaut explicitly with..." prompt.

### Documentation

- **README**: new `### Upgrade Behavior` subsection under `## Install` with a mode-selection matrix and `--force-wipe` examples. Key Design Decisions bullet updated from "Destructive installer" to "Version Gate installer".

### Verification

- `tests/v2/test_install.sh` — new runtime scenarios: light-update from v3.2.0 fixture (credentials + settings preserved, launcher refreshed), `--force-wipe` on eligible version (full wipe happens), fresh install (full wipe, "no previous installation" reason). Updated existing full-wipe test to simulate a pre-gate v3.1.0 install.
- `tests/v2/Installer.Tests.ps1` — new static assertions for `MIN_SUPPORTED_VERSION`, `-ForceWipe`, `Compare-SemVer`, `Get-InstalledVersion` in both installers.

## [3.2.1] - 2026-05-11

**Patch release.** Documentation update for Claude Opus 4.7 tokenizer behavior.

### Documentation

- **Opus 4.7 tokenizer note.** README now calls out that Opus 4.7 uses an updated tokenizer that may consume approximately 1–1.35× more tokens than Opus 4.6 for equivalent tasks — relevant when estimating Bedrock costs when switching from an older Opus model.

## [3.2.0] - 2026-05-10

**Feature release.** Completes the v3 toolchain with a Makefile, Fish shell launcher, stricter CLI handling, version subcommand, improved CI, and deeper test coverage.

### New Features

- **Makefile** for local development (`make test`, `make lint`, `make install-dry-run`, `make doctor`, per-suite targets, and `make help`).
- **Fish shell launcher support** — `install.sh` now writes a proper Fish `function claude` block to `~/.config/fish/config.fish` when Fish is installed. Fully idempotent; `juggernaut uninstall` cleans it up.
- **`juggernaut version` subcommand** (Bash + PowerShell). `--version` / `-v` flags remain supported for backward compatibility.

### Fixed

- Unknown options now exit with code 1 (in `apply`, `doctor`, and `show` for both Bash and PowerShell), showing the bad flag and a usage hint.
- `doctor` now correctly reports bearer-token storage source (no longer incorrectly says "system keychain" for profile storage).
- `ANTHROPIC_MODEL` is only written when `--opusplan` is enabled. Re-applying with `--no-opusplan` removes it.

### Changed (CI & Tooling)

- Git Bash CI job now runs full end-to-end `install.sh` scenario.
- Version sync check now validates `lib/schema.sh` and `lib/schema.ps1` fallbacks.
- All test jobs upload artifacts (retained 14 days).

### Verification

- Expanded Pester coverage for unknown options, version subcommand, etc.
- Full Bash test suite + `make ci`.

## [3.1.5] - 2026-05-10

**Patch release.** Adds a `Makefile` for local development convenience and expands CI with a Git Bash full-install scenario and test artifact upload.

### Added

- **`Makefile`.** Common development targets: `make test` (all bash suites), `make lint` (shellcheck), `make install-dry-run` (preview install without writing), `make doctor` (check active installation), plus per-suite targets (`make test-apply`, `make test-launcher`, etc.) and a `make help` summary.
- **CI: Git Bash full-install scenario.** The `test-windows-gitbash` job now runs a full `install.sh` end-to-end install (in addition to the existing dry-run), cloning from a local fixture repo, verifying the installed VERSION, and asserting no auto-apply occurred.
- **CI: test artifact upload.** All three test jobs upload their output for easier post-mortem on failures:
  - `test-unix` (ubuntu + macos): uploads `test-results/*.txt` (one file per bash test suite) as `test-results-<os>`.
  - `test-windows-gitbash`: uploads `test-results/*.txt` as `test-results-windows-gitbash`.
  - `test-windows-powershell`: uploads `pester-results.xml` as `pester-results`.
  Artifacts are retained for 14 days.
- **`.gitignore` covers `test-results/`.** The CI `tee` output directory is now excluded from version control.

## [3.1.4] - 2026-05-10

**Patch release.** Adds fish shell support to the Claude launcher installer.

### Added

- **Fish shell launcher support.** `install.sh` now writes a `function claude` block (using proper fish syntax) to `~/.config/fish/config.fish` when that file exists or fish is installed. The fish block shells out to bash to call `lib/keychain.sh` (fish cannot source bash functions), injecting `AWS_BEARER_TOKEN_BEDROCK` before exec'ing the real `claude` binary via `command claude` with `$argv`.
- **Idempotent fish install.** Re-running `install.sh` strips any existing `# BEGIN: Juggernaut Launcher` / `# END: Juggernaut Launcher` block from `config.fish` before writing, same as bash/zsh profiles.
- **`uninstall.sh` removes fish launcher block.** `~/.config/fish/config.fish` is now included in `_launcher_profile_candidates` so `juggernaut uninstall` cleans up fish profile blocks too.

### Testing

- `test_launcher.sh`: new sections verifying the fish block uses fish syntax (`function claude` / `command claude $argv` rather than `claude()` / `"$@"`), that idempotent re-install produces exactly one block, and that `uninstall.sh` correctly strips it.

## [3.1.3] - 2026-05-09

**Patch release.** Adds `juggernaut version` subcommand and adds CI enforcement that schema fallback version strings stay in sync with `VERSION`.

### Added

- **`juggernaut version` subcommand.** `juggernaut version` (and `juggernaut.ps1 version`) now print the installed version and exit 0. The existing `--version` / `-v` flags continue to work; `version` is the new canonical subcommand form, consistent with other CLI tools.
- **CI version-sync check covers `lib/schema.sh` and `lib/schema.ps1`.** The `Verify version sync` step in `.github/workflows/test.yml` now also asserts that the `${J_VERSION:-X.Y.Z}` fallback in `lib/schema.sh` and the `[string]$Version = 'X.Y.Z'` default in `lib/schema.ps1` both match `VERSION`. This catches the class of bug where a version bump updates `VERSION` and `bedrock-config.json` but forgets the schema fallbacks, causing Pester's `meta.version` assertions to fail.
- **Schema fallback strings updated to 3.1.3.**

### Testing

- `test_apply.sh`: new "juggernaut version subcommand prints semver and exits 0" and "--version flag still works (backward compat)" sections.

## [3.1.2] - 2026-05-09

**Patch release.** Hardens unknown-option handling so typos and unrecognised flags fail fast.

### Fixed

- **`juggernaut apply` now exits non-zero on unknown options.** Previously, unrecognised flags were silently ignored with an `(ignored)` warning, allowing typos to go unnoticed. The command now exits 1 and prints the unknown flag name and a usage hint.
- **`juggernaut doctor` and `juggernaut show` now exit non-zero on unknown options.** Both commands had a silent `*)` fallthrough in their option-parsing loops. They now exit 1 with a message consistent with the rest of the codebase.
- **`juggernaut.ps1 doctor` and `juggernaut.ps1 show` now exit non-zero on unknown options.** The PowerShell `RemainingArgs` loops had no default case (or a silent `default {}`). Both now write an error and exit 1.
- **`.gitignore` covers `pester-results.xml`.** The CI Pester job writes `pester-results.xml`; only `testResults.xml` was previously excluded. Both are now ignored.

### Testing

- `test_apply.sh`, `test_show.sh`, `test_doctor.sh`: new section each verifying that an unrecognised flag exits non-zero and names the offending option.

## [3.1.1] - 2026-05-09

**Patch release.** Fixes stale `doctor` remediation text after the v3 auth gate.

### Fixed

- **`juggernaut doctor` now prints explicit auth commands on failure.** Fresh installs no longer tell users to run bare `juggernaut apply`, which now intentionally rejects missing credentials on first run. The PowerShell and Bash doctor summaries now point at `juggernaut apply -Auth iam` and `juggernaut apply -Auth bedrock-api-key` / `--auth=...` instead.

### Verification

- **Doctor regression coverage added.** PowerShell and Bash tests now cover the fresh-install no-config case that surfaced the stale remediation.

## [3.1.0] - 2026-05-09

**Feature release.** Adds first-class full uninstall support.

### New Features

- **Full uninstall support.** Added `juggernaut uninstall --full` (and `-Full` on PowerShell) to completely remove Juggernaut, including the command launcher/shims (`~/.local/bin/juggernaut`, `juggernaut.cmd`, `juggernaut.ps1`) and install directory (`~/.juggernaut` or custom `JUGGERNAUT_DIR`).
- **Non-interactive full removal.** Added `--yes` / `-Yes` for confirmed, non-interactive full removal.
- **Full-removal previews.** Added `--full --dry-run` to preview exactly what will be deleted before removing files.

### Documentation

- **Uninstall docs refreshed.** Reworked the README uninstall section with clearer guidance and platform-specific full removal instructions for macOS, Linux/WSL/Git Bash, and Windows PowerShell.
- **Shell cleanup covered.** Added fish shell cleanup steps and guidance for already-loaded `claude`/`juggernaut` shell state.
- **Risk and behavior clarified.** Added a permanent deletion warning and clarified the difference between configuration cleanup and full removal.

### Other

- **Installer full-wipe path documented.** Re-running the installer remains the easiest full-wipe path for most users because it performs a destructive wipe before reinstalling.

## [3.0.8] - 2026-05-04

**Patch release.** Fixes Linux Bedrock API-key profile storage.

### Fixed

- **Linux `apply --auth=bedrock-api-key` now persists profile-storage keys.** The Bash apply path writes profile-storage keys to a per-user token file and the launcher/doctor paths read that same file.
- **`juggernaut doctor` now recognizes Linux profile token storage.** Bedrock API-key configs no longer report a missing key immediately after a successful Linux apply.
- **Installer and uninstall cleanup include the profile token file.** Wipe/reinstall and uninstall remove stale Linux profile-storage tokens.

## [3.0.7] - 2026-05-04

**Patch release.** Suppresses Git's detached-HEAD advisory during pinned release installs.

### Fixed

- **Pinned Linux/macOS installs are quiet again.** `install.sh --version vX.Y.Z` now disables Git's detached-HEAD advice when cloning or checking out a tag, including the dirty-install backup path.
- **PowerShell pinned installs get the same cleanup.** `install.ps1 -Version vX.Y.Z` now suppresses the same Git advisory on tagged installs.

## [3.0.6] - 2026-05-04

**Patch release.** Fixes the `opusplan` repair path and hardens Bedrock API key entry across Windows, macOS, and Linux.

### Fixed

- **`opusplan` is preserved as a routing mode, not persisted as a model ID.** If Claude Code writes `"opusplan"` into a model field, `juggernaut apply` now translates that state into `juggernaut.opusplan = true` and `env.ANTHROPIC_MODEL = "opusplan"` while restoring top-level `.model` and `juggernaut.model` to a real Bedrock model ID. Explicit `--model=opusplan` / `-Model opusplan` is rejected with a clear error.
- **Long Bedrock API key paste path is hardened.** Bash now uses Readline for the normal interactive paste prompt, and PowerShell uses `[Console]::ReadLine()` instead of `Read-Host`. Optional clipboard input is available when terminal paste is unreliable.
- **Settings writes are more robust.** Backup creation failures now warn and continue, while PowerShell atomic write failures are treated as real failures instead of reporting false success.

## [3.0.5] - 2026-05-03

**Patch release.** Adds a `juggernaut doctor` check that detects when Claude Code's `/model` UI has poisoned the top-level `.model` field with `"opusplan"`, causing infinite Bedrock retries.

### Added

- **`juggernaut doctor` detects `opusplan` poisoning of top-level `.model`.** Claude Code's `/model` UI can write the literal string `"opusplan"` into the top-level `.model` field of `settings.json`. Claude Code then sends that string to Bedrock as a model ID; Bedrock rejects it and Claude Code retries on a fixed schedule, hanging every session. Doctor now surfaces a `WARN` in the "Region & Models" section when `top-level .model == "opusplan"` and points at `juggernaut apply` as the repair. `opusplan` is a routing mode for `env.ANTHROPIC_MODEL` and belongs only there — never in top-level `.model`.

### Notes

- `juggernaut apply` already repairs the poisoned state idempotently (`config_merge_juggernaut_block` rewrites top-level `.model` from the stored block on every run). No apply-side change was needed; the gap was purely that doctor did not surface the broken state.

## [3.0.4] - 2026-05-04

**Patch release.** Fixes Windows installer one-liner triggering Microsoft Defender's AMSI fileless-malware heuristics.

### Fixed

- **Windows installer one-liner no longer trips Microsoft Defender.** The `& ([scriptblock]::Create((irm ...)))` form matched Defender's AMSI fileless-malware heuristics (`Trojan:PowerShell/Powdow`, `Trojan:Script/Wacatac.*!ml`) independent of script content — AMSI double-scans the command string and the constructed scriptblock body. Replaced with a download-then-run one-liner: `irm -OutFile $p`, `Unblock-File $p`, execute the file, then `Remove-Item $p`. Same one-line paste UX; Defender scans the file on disk via its static-analysis path. Follows Microsoft's own pattern for `dotnet-install.ps1`.

### Changed

- `install.ps1` `| iex` guard error message now steers users to the download-then-run form instead of the old `[scriptblock]::Create` form.
- README.md and QUICKSTART.md Windows one-liners updated to v3.0.4 form. Old tagged releases still have the old `[scriptblock]::Create` text in their checked-in `install.ps1` headers — those tags continue to work but Defender may flag the advertised command for pre-v3.0.4 tags.

## [3.0.3] - 2026-05-04

**Patch release.** Fixes API key paste truncation on Linux, macOS, and PowerShell when using `juggernaut apply --auth=bedrock-api-key`.

### Fixed

- **API key paste on Linux/macOS/PowerShell.** `juggernaut apply --auth=bedrock-api-key` no longer drops pasted keys under tmux, screen, SSH sessions, or long-key Windows Terminal clipboards. Root cause was `read -s < /dev/tty` (bash) and `Read-Host -AsSecureString` (PowerShell) — both suppress bracketed-paste sequences and have terminal line-buffer caps that silently truncate long keys. Both are replaced by paste-safe implementations.

### Added

- **Piped stdin key input.** The API key can now be passed via stdin pipe: `echo $KEY | juggernaut apply --auth=bedrock-api-key`. This is the recommended path for scripts, CI/CD, and anywhere paste truncation is a concern.
- **Truncation sanity check.** Keys under 40 characters are rejected with an error that steers toward the pipe form. Bedrock API keys are 100–2400+ chars in practice; anything shorter indicates a truncation failure.

### Changed

- **Interactive key prompt is now visible.** The prompt shows `>` and echoes typed/pasted characters instead of masking them with `*`. The key is not a shoulder-surf secret — it is immediately written to `settings.json` and the system keychain/DPAPI store. Masking provided no meaningful security and was the direct cause of the paste-truncation bug.

## [3.0.2] - 2026-05-03

**Patch release.** Fixes Windows long-form Bedrock API key storage via DPAPI and adds bearer token utilities.

### Added

- **DPAPI-backed bearer token storage.** Long-form Bedrock API keys (>1280 chars) now persist to `~/.juggernaut/bearer-token.dpapi.bin` on Windows instead of silently failing in Credential Manager.
- **PowerShell bearer token functions.** `Save-BearerToken`, `Read-BearerToken`, and `Remove-BearerToken` in `lib/keychain.ps1` for manual key management.
- **`dpapi_get` shell function.** Bash/zsh reads bearer token from DPAPI file on Git Bash/Cygwin.
- **`bearer_token_get` shell function.** Bash/zsh tries DPAPI first then keychain.
- **auth.storage option.** The Juggernaut block now supports `auth.storage` field to specify storage backend (`profile`, `keychain`, or `dpapi`).

### Changed

- **Doctor reporting.** `juggernaut doctor` now reports the bearer token storage backend (DPAPI file vs Credential Manager/system keychain).

### Fixed

- **Windows long-form Bedrock API keys.** On Windows, `apply -Auth bedrock-api-key` now correctly uses the DPAPI file for long-form keys (>~1280 chars) instead of silently failing in Credential Manager. Short keys (~≤1280 chars) still use Credential Manager.

### Notes

- DPAPI storage is per-user only; it does not sync across machines.

## [3.0.1] - 2026-05-02

**Patch release.** Closes the keychain → Claude Code hand-off gap introduced by v3.0.0's removal of the shell-profile fallback.

### Added

- **Claude launcher wrappers.** A bracketed `claude()` shell function appended to `~/.bashrc`/`~/.zshrc`/`~/.profile` (Unix) and a matching `function claude` block in `$PROFILE.CurrentUserCurrentHost` (PowerShell) now read `AWS_BEARER_TOKEN_BEDROCK` from the OS keychain and inject it into the child process's environment before invoking the real `claude` binary. Fixes the class of "fresh shell with `CLAUDE_CODE_USE_BEDROCK=1` in settings.json hangs on `claude`" failures. Installers place both automatically; uninstall strips them. The shell-function approach (not a file-on-disk symlink) survives Anthropic's `claude update` self-rewrites that would clobber `~/.local/bin/claude`.
- **Doctor launcher check.** `juggernaut doctor` now includes a **Launcher** section that warns when Bedrock is active, no bearer token is in env, and no launcher block is present in any shell profile — naming the fix ("re-run the installer or set `AWS_BEARER_TOKEN_BEDROCK`"). Not-applicable for IAM auth.
- **Launcher test matrices.** `tests/v2/test_launcher.sh` (bash cases: env preservation, keychain hit, keychain miss, keychain error fall-through, keychain lib absent, argv passthrough, install idempotency, uninstall strip) and `tests/v2/Launcher.Tests.ps1` (Pester cases: static source checks, idempotent install/uninstall of the profile block, function precedence, runtime behavior via a stub `claude.cmd`).

### Changed

- **Louder keychain-store failure on Windows.** `Set-KeychainEntry` now surfaces the Win32 error code when `CredWrite` fails (instead of returning `$false` silently), and `apply` prints a yellow warning when it falls back from keychain to profile storage. This makes the Windows long-key limitation (below) obvious at the moment it bites, rather than only at `claude` launch time.

### Notes

- No `settings.json` schema change. The launcher is purely a runtime hand-off — it never writes to settings or to the keychain, only reads.
- The launcher falls through silently on any keychain error so `claude` still launches (users can still pass `AWS_BEARER_TOKEN_BEDROCK` directly or use IAM auth).
- Unix uninstall only removes a `~/.local/bin/claude` entry if it is a symlink (legacy v3.0.x-dev artifact). A regular file at that path — such as Anthropic's own `claude` binary — is never touched.
- Editor / IDE integrations that invoke the `claude` binary directly, bypassing interactive shells and the PowerShell profile, will not get the env injection — they must set the token themselves.

## [3.0.0] - 2026-05-01

**Breaking release.** Clean break from v1 and v2's dual-code-path setup. Re-run the installer to upgrade — there is no migration script.

### Removed

- **v1 shell-profile-only mode** — every root-level v1 script (`setup`, `setup-claude-bedrock.{sh,ps1}`, `apply-config.{sh,ps1}`, `validate-setup.{sh,ps1}`, root `uninstall.{sh,ps1}`, `test.sh`), every v1 library (`lib/migrator.{sh,ps1}`, `lib/upgrade_banner.{sh,ps1}`), the `migrate` subcommand, and every v1 test fixture deleted. The `--legacy-v1`, `-LegacyV1`, `JUGGERNAUT_USE_V2`, `JUGGERNAUT_USE_V1`, `JUGGERNAUT_SUPPRESS_DEPRECATION`, `JUGGERNAUT_PS_V1_SCAN`, `JUGGERNAUT_FORCE_MIGRATION_PROMPT`, and `--force-migration-prompt` gates are gone.
- **Shell-profile fallback** — `lib/profile_writer.{sh,ps1}`, `--no-shell-fallback`/`--shell-fallback-only` flags, the orphaned `keychain_get_command`/`Get-KeychainRetrievalExpression` helpers, and every profile-related doctor/show/uninstall code path deleted. `settings.json` is the sole output.
- **Installer auto-apply** — `--configure`/`-Configure`, `--yes`/`-Yes`, `--keep-all-backups`/`-KeepAllBackups`, and `SETUP_ARGS` are gone. Installers never invoke `juggernaut apply`.

### Changed (breaking)

- **Installer is destructive wipe-and-reinstall.** Every run of `install.sh` / `install.ps1` strips legacy `# BEGIN: Juggernaut` and `# BEGIN: Claude Code Bedrock Configuration` blocks from all known shell-profile paths, removes the `juggernaut` key from `~/.claude/settings.json`, and deletes the `juggernaut-bedrock` OS-keychain entry before placing fresh files. Pre-wipe summary printed in every run. `--dry-run` / `-DryRun` previews without writing.
- **`CLAUDE_CODE_USE_BEDROCK=1` now gated behind validated auth.** `juggernaut apply` refuses to write it unless `aws sts get-caller-identity` succeeds, `AWS_BEARER_TOKEN_BEDROCK` is set, or a `juggernaut-bedrock` keychain entry exists. Pass `--auth=iam` or `--auth=bedrock-api-key` (or `-Auth iam` / `-Auth bedrock-api-key` on PowerShell) to confirm. Internally threaded as `J_AUTH_VALIDATED=true` into `lib/schema.{sh,ps1}`.
- **Mantle routing enabled by default.** `--mantle`/`-Mantle` replaced with `--no-mantle`/`-NoMantle`. Auto-enable on bearer-token detection removed (Mantle is always on unless opted out).
- **Windows profile coverage.** Installer scans `Documents\WindowsPowerShell\profile.ps1` (5.1) and `Documents\PowerShell\profile.ps1` (7), plus `$PROFILE.AllUsersAllHosts` and `$PROFILE.CurrentUserAllHosts`. OneDrive-redirected `Documents\` followed automatically. Non-admin runs warn-and-skip AllUsers paths.

### Added

- **Opusplan drift diagnostic.** `juggernaut doctor` now compares `.env.ANTHROPIC_MODEL` in settings vs. the Juggernaut block and WARNs on mismatch when `opusplan` is enabled. Catches external `ANTHROPIC_MODEL` overrides.

### Migration

Re-run the installer. There is no other upgrade path.

## [2.3.4] - 2026-05-01

### Fixed

- **Linux doctor scope detection** — running `doctor --v2` from `$HOME` no longer reports the user settings file as both user and project scope.
- **Linux apply option parsing** — `--bedrock-key VALUE` now works in addition to `--bedrock-key=VALUE`.
- **Linux doctor keychain validation** — keychain shell fallback stubs no longer count as a valid API key when the OS keychain is empty.

## [2.3.3] - 2026-05-01

### Fixed

- **PowerShell doctor credentials** — `doctor --v2` now fails when config says `auth.storage=keychain` but the OS keychain has no Bedrock API key, even if a shell fallback block still contains the keychain lookup stub.
- **Pinned install examples** — README and QUICKSTART now pin the installer version to v2.3.3 so release-tagged install commands cannot drift to a later branch checkout.

## [2.3.2] - 2026-05-01

### Fixed

- **PowerShell migration cleanup** — `migrate -Clean -Yes` now scans the canonical PowerShell profile paths and removes any Juggernaut-managed profile block, including stale blocks left by failed v2.3.0/v2.3.1 upgrade attempts.
- **PowerShell upgrade detection** — marked v2 shell fallback blocks are no longer reported as v1 blocks by the upgrade banner.
- **PowerShell banner output** — installer upgrade banners now use ASCII borders/arrows to avoid mojibake in legacy Windows consoles.

## [2.3.1] - 2026-05-01

### Fixed

- **Windows installer one-liner guard** — `install.ps1` now detects the fragile `irm ... install.ps1 | iex` invocation path and exits with a clear message recommending the safer scriptblock form.
- **Windows install docs** — README and QUICKSTART pin Windows examples to the scriptblock installer command for v2.3.1.

## [2.3.0] - 2026-04-30

### Migration Notes

**v2 is now the default.** Running `juggernaut <subcommand>` activates v2 without any extra flag. Pass `--legacy-v1` (or set `JUGGERNAUT_USE_V2=0`) to keep the v1 shell-profile-only path. The `--v2` flag is accepted as a no-op alias for backwards compatibility.

The installer now shows an upgrade banner when it detects a v1 profile block or version change. The banner explains the v2 settings.json migration target, asks before migrating, and requires `--yes` or `--legacy-v1` for non-interactive installs.

### Changed (breaking default)

- **v2 is ON by default.** `juggernaut` and `juggernaut.ps1` now default `JUGGERNAUT_USE_V2` to `1` instead of `0`. CI scripts or wrappers that pinned `JUGGERNAUT_USE_V2=0` can continue to do so — explicit `=0` is a supported first-class opt-out.
- **Subcommand gate exits 2 (not 0).** `commands/show`, `doctor`, `migrate`, and `uninstall` now exit 2 with an error message when invoked standalone with `JUGGERNAUT_USE_V2=0`. Previously they silently exited 0 with a "not active" note.

### Added

- **Upgrade banner** (`lib/upgrade_banner.sh`, `lib/upgrade_banner.ps1`) — detects v1 profile blocks and version upgrades on installer entry. Shows version diff, prompts for migration consent. Non-TTY installs require `--yes` or `--legacy-v1`; aborts with exit 3 otherwise.
- **Unified profile-path source of truth** (`lib/profile_paths.sh`, `lib/profile_paths.ps1`) — single canonical list of v1 candidate profiles consumed by `apply`, `migrate`, `uninstall`, `doctor`, and `upgrade_banner`.
- **Shared PowerShell arg-parser** (`lib/arg_parsing.ps1`) — `Convert-GnuStyleArgs` extracted from `juggernaut.ps1` so `install.ps1` can dot-source it without duplication.
- **Doctor v1 artifact awareness** — `doctor` now reports a WARN when a v1 profile block coexists with v2 settings (hints `juggernaut migrate --clean`), and an INFO when only a v1 block is present (hints `juggernaut apply`). Previously a v1-only machine reported FAIL as if unconfigured.
- **Backup rotation** — installers keep the 5 most-recent `.backup.*` directories and delete older ones. Pass `--keep-all-backups` to opt out.
- **Windows shim install-dir resolver** — `juggernaut.ps1` and `juggernaut.cmd` shims now read `juggernaut-install-dir.txt` at runtime so moving the install directory works after updating the `.txt`.
- **PowerShell v1 parser** (`ConvertFrom-MigratorV1Block`) — extended to parse `$env:KEY = 'VALUE'` lines from PowerShell-style v1 profile blocks. Ships behind `JUGGERNAUT_PS_V1_SCAN=1` opt-in; default-on planned for 2.4.0.
- **v1 deprecation notice** — running any subcommand via `--legacy-v1` now prints a one-line deprecation notice to stderr. Suppress with `JUGGERNAUT_SUPPRESS_DEPRECATION=1`.
- **`--yes` / `--legacy-v1` / `--keep-all-backups` installer flags** (`install.sh`, `install.ps1`).

### Deprecated

- **v1 shell-profile-only mode** — reachable via `--legacy-v1` or `JUGGERNAUT_USE_V2=0`. Removal planned for v3.0.

### Fixed

- `apply.ps1` no longer sets `$env:JUGGERNAUT_USE_V2 = '1'` unconditionally on load (was asymmetric with `apply.sh`).
- `Convert-InstallerApplyArgs` duplication in `install.ps1` removed; replaced with dot-sourced `lib/arg_parsing.ps1`.
- Profile scan candidates are now identical across `apply`, `migrate`, `uninstall`, and `doctor` (no more detection drift).

## [2.2.5] - 2026-04-26

### Fixed

- **Auth-conflict guard** — `apply` now detects when the stored Juggernaut block says `auth.mode = "iam"` but `AWS_BEARER_TOKEN_BEDROCK` is live in the environment (or a key exists in the system keychain). It warns and auto-corrects to `bedrock-api-key` with `--preserve-key`. Passing `--auth=iam` explicitly suppresses the guard. Fixes silent misconfiguration caused by earlier botched releases.
- **Migrator auth inference** — `migrator_parse_v1_block` / `ConvertFrom-MigratorV1Block` now infer `bedrock-api-key` from v1 blocks that export `AWS_BEARER_TOKEN_BEDROCK` even when the `# Auth mode:` metadata comment is absent or says `iam`.
- **Preserve-key probe widened** — `--preserve-key` / `-PreserveKey` now probes env → keychain → shell profile unconditionally, regardless of the stored `auth.storage` preference. Previously a corrupted `storage=keychain` + empty keychain would immediately fail.
- **Doctor auth-mode contradiction** — `doctor` now emits a WARN (not a silent note) when `auth.mode = "iam"` is stored but `AWS_BEARER_TOKEN_BEDROCK` is present, with a remediation hint to run `juggernaut apply --v2`.
- **Version bumped to 2.2.5** in `VERSION`, `bedrock-config.json`, and v2 schema defaults.

## [2.2.4] - 2026-04-25

### Fixed

- **Version drift** — `commands/apply.sh` and `commands/apply.ps1` now read the repo `VERSION` file at runtime instead of using baked-in literals. Safety fallbacks in `lib/schema.sh` and `lib/schema.ps1` bumped to `2.2.4`.
- **Fish API-key escaping** — profile writer now uses POSIX `'abc'\''def'` single-quote escaping for bedrock API keys across bash/zsh/fish. Keys containing `'`, `$`, backslashes, or backticks are preserved verbatim.
- **CRLF robustness on Windows Git Bash** — `profile_writer_has_block`, `profile_writer_remove_block`, and `migrator_has_v1_block` now normalize CRLF line endings on read so profile detection and migration work correctly against profiles with Windows line endings.
- **Persistent migration decline** — declining the v1→v2 migration prompt now writes a `# MigrationDeclined: <timestamp>` marker into the v1 block so future `apply` runs do not re-prompt. Pass `--force-migration-prompt` (bash) or `-ForceMigrationPrompt` (PowerShell) to bypass the marker for one run.
- **Destructive installer upgrade** — `install.sh` and `install.ps1` now clone into `${INSTALL_DIR}.new` and atomically swap into place after backing up the existing install. If the clone fails, the original install is preserved untouched.
- **Lock-timeout constants** — `lib/config_manager.sh` now defines `CONFIG_LOCK_TIMEOUT_SECS`/`CONFIG_STALE_LOCK_SECS`; `lib/config_manager.ps1` defines `$Script:ConfigLockTimeoutMs`. Prior hard-coded values consolidated.
- **Keychain error signalling** — `keychain_get` (bash) now returns `0` for found, `1` for not-found, and `2` for tool errors. `Get-KeychainEntry` (PowerShell) returns `$null` for not-found and throws on tool errors so callers can distinguish absence from failure.
- **CLI help polish** — `apply.sh --help` now documents the `[bash|zsh|fish]` positional argument.
- **Version bumped to 2.2.4** in `VERSION`, `bedrock-config.json`, docs, and v2 defaults.

## [2.2.3] - 2026-04-25

### Fixed

- **Dirty installer upgrades** — Unix and Windows installers now detect local changes in an existing install directory, back it up as `.backup.YYYYMMDD_HHMMSS`, and clone a fresh release instead of failing during `git checkout`.
- **Installer testability** — installers accept `JUGGERNAUT_REPO_URL` so tests can exercise upgrade behavior against a local tagged repository.
- **Version bumped to 2.2.3** in `VERSION`, `bedrock-config.json`, docs, and v2 defaults.

## [2.2.2] - 2026-04-25

### Fixed

- **Installed launcher dispatch** — Unix launchers now resolve symlinks before dispatching, so `~/.local/bin/juggernaut` finds the installed `commands/` directory.
- **PowerShell launcher dispatch** — Windows PowerShell dispatch now resolves the launcher root defensively before loading subcommands.
- **Profile-backed API-key upgrades** — `apply --v2 --auth=bedrock-api-key --preserve-key --storage=profile` can reuse an existing Juggernaut-managed profile key.
- **Shell profile targeting** — Bash apply now prefers the user's login shell from `$SHELL`, avoiding accidental `.bashrc` writes for zsh/fish users.
- **Explicit keychain safety** — Bash apply now fails closed when explicit keychain storage fails instead of silently falling back to plaintext profile storage.
- **PowerShell 1M context default** — PowerShell fresh apply now matches Bash by defaulting 1M context on.
- **Version bumped to 2.2.2** in `VERSION`, `bedrock-config.json`, docs, and v2 defaults.

## [2.2.1] - 2026-04-24

### Fixed

- **Windows doctor scope reporting** — `doctor --v2 --scope=user` no longer treats `~/.claude/settings.json` as both user and project config when run from the Windows home directory.
- **Windows shell fallback diagnostics** — doctor now reads PowerShell profile fallback blocks and uses recorded profile paths before falling back to Bash-style profile guesses.
- **Windows show fallback display** — show now displays the PowerShell profiles written by v2 instead of reporting `~/.bashrc` when PowerShell profile paths are recorded.
- **Version bumped to 2.2.1** in `VERSION` and `bedrock-config.json`.

## [2.2.0] - 2026-04-24

### Upgrade Notes

- `./setup` now defaults to the v2 settings.json-first flow. This is the recommended path for new installs and upgrades.
- The older shell-profile-only v1 flow remains available for compatibility with `./setup --legacy-v1` or `./setup --v1`.
- Windows users should run `juggernaut apply --v2 --auth=bedrock-api-key` or `juggernaut apply --v2 --auth=iam` after install; the installer itself remains install-only unless `-Configure` is passed.

### Changed

- **v2 is the default setup path** — fresh `./setup` runs now route to v2 apply; v1 remains available with `--legacy-v1` / `--v1` for compatibility.
- **Windows profile fallback** — v2 PowerShell apply writes PowerShell profile blocks instead of Bash `.bashrc` blocks on Windows, covering both Windows PowerShell 5.1 and PowerShell 7 profile locations.

### Fixed

- **Windows keychain storage** — PowerShell v2 now writes Bedrock API keys directly to Windows Credential Manager instead of shelling through `cmdkey`, avoiding failures with generated key characters.
- **No silent plaintext fallback for explicit keychain use** — if users explicitly request keychain storage and it fails, apply now stops with a clear message instead of downgrading to profile storage.
- **Uninstall cleanup** — v2 uninstall removes Juggernaut blocks from Windows PowerShell profile targets as well as Unix-style shell profiles.
- **Version bumped to 2.2.0** in `VERSION` and `bedrock-config.json`.

## [2.1.3] - 2026-04-24

### Fixed

- **Windows configure command compatibility** — `juggernaut apply --v2 --auth=bedrock-api-key` now works from the PowerShell launcher exactly as shown in the README and release notes.
- **PowerShell GNU-style flags** — the PowerShell dispatcher now translates documented `--flag` and `--flag=value` options into native PowerShell parameter binding for all v2 subcommands.
- **Windows HOME fallback** — `apply.ps1` no longer fails when `$env:HOME` is missing; it falls back to `$env:USERPROFILE` or the Windows user-profile folder.
- **Regression coverage** — added a Pester test for the release-note style Bedrock API-key apply command with `$env:HOME` absent.
- **Version bumped to 2.1.3** in `VERSION` and `bedrock-config.json`.

## [2.1.2] - 2026-04-24

### Fixed

- **Installers are install-only by default** — `install.sh` and `install.ps1` no longer auto-run setup or mutate Claude/AWS profile configuration after creating the launcher.
- **Explicit configure path** — installers now print `juggernaut apply --v2 --auth=bedrock-api-key` and `juggernaut apply --v2 --auth=iam` as separate next steps; advanced users can opt into immediate configuration with `--configure` / `-Configure`.
- **Bearer-token preservation** — IAM profile fallback no longer clears `AWS_BEARER_TOKEN_BEDROCK`, so API-key credentials are not wiped from new shells.
- **Windows installer hotfix** — legacy PowerShell setup accepts its empty default auth value, accepts `bedrock-api-key`, and maps it into the existing Bedrock API-key setup flow.
- **Pinned install commands** — README install examples pass the release version explicitly so tagged raw installer URLs stay pinned instead of updating an existing install to `main`.
- **Version bumped to 2.1.2** in `VERSION` and `bedrock-config.json`.

## [2.1.0] - 2026-04-23

### Added

- **Installer launchers** — Unix installers repair executable bits and create/update `~/.local/bin/juggernaut`; Windows installers create user-local PowerShell and `.cmd` shims.
- **Bedrock API-key auth mode** — v2 now persists `auth.mode = "bedrock-api-key"` and treats legacy `"api-key"` as a read-only compatibility alias that is rewritten on the next apply or migrate.
- **Bearer-token detection** — `AWS_BEARER_TOKEN_BEDROCK` is detected as a first-class auth source, with Mantle enabled by default when no explicit Mantle preference is supplied.
- **Installer acceptance tests** — Bash and Pester coverage now checks installer permissions, launcher creation, and post-install messaging.

### Changed

- **Migration confirmation** — `apply --v2` no longer silently migrates v1 shell profile blocks. Interactive runs prompt, non-interactive runs require `--yes`, and `--dry-run` writes nothing.
- **Model defaults** — Opus now defaults to `global.anthropic.claude-opus-4-7` without a `[1m]` suffix because Opus 4.7 has native 1M context on Bedrock.
- **Doctor/show output** — credentials, Mantle, auth labels, and source details are calmer and consistent across Bash and PowerShell.
- **Version bumped to 2.1.0** in `VERSION` and `bedrock-config.json`.

### Fixed

- **Codacy static-analysis finding** — removed the unused `active_path` assignment in `commands/show.sh`.
- **IAM false warnings** — bearer-token users no longer receive IAM credential warnings under Bedrock API-key auth; mixed credentials are reported as informational notes.

## [2.0.0] - 2026-04-21

### Added

- **`juggernaut` v2 CLI** — new settings.json-first approach replaces shell profile-only v1. Activated with `--v2` flag or `JUGGERNAUT_USE_V2=1`.
- **`juggernaut apply`** — configures Claude Code via `~/.claude/settings.json` (user scope) or `./.claude/settings.json` (project scope), with optional shell profile fallback. Supports `--dry-run`, `--force`, `--scope=user|project`, `--auth=iam|api-key`, `--1m-context`, `--opusplan`, `--effort`, `--mantle`, and more.
- **`juggernaut show`** — prints current Juggernaut configuration from settings.json for both user and project scopes.
- **`juggernaut doctor`** — read-only diagnostics: checks both scopes, credentials, region/models, Mantle status, and drift between settings.json and the shell fallback.
- **`juggernaut migrate`** — migrates a v1 shell profile block to settings.json. Supports `--dry-run`, `--clean`, `--rollback`.
- **`juggernaut uninstall`** — safely removes the Juggernaut block from settings.json (all scopes with a block by default), shell profiles, and OS keychain. Supports `--dry-run`, `--force`, `--scope=user|project`.
- **`lib/config_manager`** — atomic read/merge/write of settings.json with backup rotation (5 most recent), best-effort file locking, and file-mode preservation.
- **`lib/schema`** — constructs and validates the Juggernaut JSON block; single source of truth via `bedrock-config.json`.
- **`lib/profile_writer`** — writes/removes the `# BEGIN/END: Claude Code Bedrock Configuration` block in shell profiles. Supports bash, zsh, and fish.
- **`lib/keychain`** — OS keychain abstraction for macOS (Keychain), Linux (secret-tool), and Windows (Credential Manager / cmdkey).
- **`lib/migrator`** — detects and migrates v1 config blocks; preserves profile block as compatibility fallback with annotated notice.
- **`lib/doctor`** — read-only diagnostics library used by the doctor command.
- **PowerShell parity** — all v2 commands have `.ps1` equivalents in `commands/` and `lib/`, tested with Pester 5.
- **Full test coverage** — bash integration tests (`tests/v2/test_*.sh`) and Pester 5 tests (`tests/v2/*.Tests.ps1`) for all commands and library modules.

### Changed

- **Settings.json-first** — v2 stores all configuration under a `juggernaut` key in `settings.json`. The shell profile block is now an optional fallback.
- **Scope support** — `--scope=user` (default, `~/.claude/settings.json`) and `--scope=project` (`./.claude/settings.json`).
- **Auth mode persistence** — the `--auth=iam|api-key` choice is stored in the Juggernaut block and auto-detected on re-run.
- **Version bumped to 2.0.0** in both `VERSION` and `bedrock-config.json`.

### Notes

- **Backwards compatible** — existing v1 profile blocks continue to work. Use `juggernaut migrate` to upgrade.

[5.2.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.1
[5.2.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.0
[5.1.6]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.1.6
[5.1.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.1.5
[5.1.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.1.4
[5.1.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.1.3
[Unreleased]: https://github.com/jpvelasco/juggernaut/compare/v6.7.2...HEAD
[6.7.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.7.2
[6.7.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.7.1
[6.7.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.7.0
[6.6.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.6.5
[6.6.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.6.4
[6.6.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.6.3
[6.6.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.6.2
[6.6.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.6.1
[6.6.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.6.0
[6.5.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.5.2
[6.5.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.5.1
[6.5.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.5.0
[6.4.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.4.0
[6.3.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.3.2
[6.3.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.3.1
[6.3.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.3.0
[6.2.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.2.0
[6.1.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.1.0
[6.0.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v6.0.0
[5.6.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.6.2
[5.6.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.6.1
[5.6.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.6.0
[5.5.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.5.0
[5.4.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.4.0
[5.3.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.3.4
[5.3.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.3.3
[5.3.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.3.2
[5.3.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.3.1
[5.3.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.3.0
[5.2.9]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.9
[5.2.8]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.8
[5.2.7]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.7
[5.2.6]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.6
[5.2.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.5
[5.2.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.4
[5.2.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.3
[5.2.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.2.2
[5.0.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.0.4
[5.0.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.0.3
[5.0.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.0.2
[5.0.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.0.1
[5.0.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v5.0.0
[4.0.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.4
[4.0.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.3
[4.0.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.2
[4.0.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.1
[4.0.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.0
[3.2.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.3
[3.2.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.2
[3.2.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.1
[3.2.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.0
[3.1.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.1.5
[4.2.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.2.4
[4.2.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.2.3
[4.2.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.2.2
[4.2.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.2.1
[4.2.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.2.0
[4.2.6]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.2.6
[4.2.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.2.5
[4.1.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.1.0
[4.0.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.4
[4.0.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.3
[4.0.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.2
[4.0.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.1
[4.0.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v4.0.0
[3.2.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.3
[3.2.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.2
[3.2.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.1
[3.2.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.2.0
[3.1.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.1.5
[3.1.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.1.4
[3.1.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.1.3
[3.1.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.1.2
[3.1.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.1.1
[3.1.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.1.0
[3.0.8]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.8
[3.0.7]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.7
[3.0.6]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.6
[3.0.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.5
[3.0.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.4
[3.0.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.3
[3.0.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.2
[3.0.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.1
[3.0.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v3.0.0
[2.3.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.3.4
[2.3.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.3.3
[2.3.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.3.2
[2.3.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.3.1
[2.3.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.3.0
[2.2.5]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.2.5
[2.2.4]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.2.4
[2.2.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.2.3
[2.2.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.2.2
[2.2.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.2.1
[2.2.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.2.0
[2.1.3]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.1.3
[2.1.2]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.1.2
[2.1.1]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.1.1
[2.1.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.1.0
[2.0.0]: https://github.com/jpvelasco/juggernaut/releases/tag/v2.0.0
