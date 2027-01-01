# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Provider-level proxy for OpenAI-compatible providers**: OpenAI-compatible v8
  provider groups now accept a shared `proxy-url` that is inherited by every key,
  while an explicit key-level `proxy-url` continues to override the provider
  default. Credential synthesis, auth-index mapping, configuration validation,
  change details, and config examples include the group default. The
  `/ai-providers` frontend exposes the provider proxy with a compact inheritance
  badge and tooltip,
  preserves the setting across provider/key edits, and uses the effective proxy
  for connectivity and model-discovery probes.

### Fixed

- Merged `upstream/main` at `96d7d7bb7` (`v8.2.0`) into `dev`: 9 commits, 101 files changed
  (+13,372 / -2,020) after the previous sync point `c4aacbfdb` (`v8.1.43`). The 8 conflicted files
  were `.env.cluster.example` (fork Home URL plus upstream's v8 certificate path),
  `docs/management-api-v8.md` (fork API-key-name documentation plus upstream's v0 quota-removal
  note and a new "Fork-kept legacy routes" section), `internal/api/server_management.go`, and five
  import blocks (`internal/api/server_management_v8_test.go`,
  `internal/runtime/executor/gemini_executor_compaction_test.go`,
  `internal/runtime/executor/kimi_executor.go`, `internal/runtime/executor/meta_executor_execute.go`,
  `sdk/cliproxy/plugin_model_refresh_test.go`) resolved as the union of both sides with the fork
  module path `github.com/blackhiden/CLIProxyAPI/v8`. Upstream retired the built-in
  `/v0/management` surface; the fork resolved that as a hybrid: the retirement and its
  `retiredManagementRoutes` reservation stay, and the fork re-registers the legacy endpoints that
  cpauk/cpa-usage-keeper and the fork-only status panels still call (`config`, `debug`,
  `usage-queue`, `auth-api-keys`, the provider key lists, `auth-files`, `auth-files/status`,
  `request-log-by-id/:id`, `api-call`, `status`, `quota-status`). Auto-merged upstream files that
  still carried the upstream module path (4 new tests) were rewritten to the fork path. Upstream's
  compaction-summary validation, Claude continuity predecessor fixes, Antigravity transient-404
  retry, plugin static model-priority re-arbitration, and Codex client version update were
  incorporated while the fork's OAuth proxy override, Live Flow, `api-key-names`,
  request-timeout, provider-level proxy, RESP/TCP fixes, and compose defaults stayed intact.
- **Docker build failed without the frontend submodule**: the `react-builder` stage copied
  `frontend/package.json` and `frontend/bun.lock` unconditionally, so `docker build` failed with
  `"/frontend/package.json": not found` when the `frontend` git submodule was not initialized
  (fresh clone without `--recurse-submodules`, git worktree, or source archive). The stage now
  copies `frontend/` and falls back to the checked-in `static/management.html` when
  `frontend/package.json` is absent; `docker-build.sh` initializes submodules when
  `frontend/package.json` is missing.
- Merged `upstream/main` at `c4aacbfdb` (`v8.1.43`) into `dev`: 7 commits, 54 files changed
  (+9,509 / -815) after the previous sync point `ca3da71e2` (`v8.1.41`). The 9 conflicted files
  were eight import blocks plus the `Handler` struct field list in
  `internal/api/handlers/management/handler.go`; each import block kept the union of both sides
  with every module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`, and the struct kept
  the union of both field sets (upstream's `pluginModelRefreshHook` and
  `enabledPluginsModelRefreshHook` plus the fork's `statusMu`, `startedAt`, and `watcherState`).
  Auto-merged upstream files that still carried the upstream module path (11 new files) were
  rewritten to the fork path. Upstream's shared OAuth reauthorization logic in the SDK, plugin
  model registration refresh API/SDK, Antigravity Hub fallback and changelist map 2.43.1, Gemini
  responses compaction trigger, Claude headerless continuity lineage isolation, and VMcard
  sponsorship READMEs were incorporated while the fork's OAuth proxy override, Live Flow,
  `api-key-names`, request-timeout, provider-level proxy, RESP/TCP fixes, and compose defaults
  stayed intact.
- Merged `upstream/main` at `ca3da71e2` (`v8.1.41`) into `dev`: 11 commits, 41 files changed
  (+5,737 / -298) after the previous sync point `d7cf8b619`. The 2 conflicted files
  (`internal/runtime/executor/claude_cloaked_cache_repro_test.go`,
  `internal/runtime/executor/claude_executor_thread_beta_policy_test.go`) were import blocks
  resolved as the union of both sides with every module path rewritten to
  `github.com/blackhiden/CLIProxyAPI/v8`; upstream's newly used imports
  (`internal/runtime/executor/helps`, `internal/clienterror`, `internal/interfaces`,
  `sdk/api/handlers/claude`, `ojson`, `gin`) were kept. Auto-merged upstream files that still
  carried the upstream module path (5 new regression tests) were rewritten to the fork path.
  Upstream's Claude trailing-prompt preservation in shared `currentDate` text blocks, unknown
  thread `previous_message_id` handling, stream chunk history skip handling, paired terminal
  error preservation after post-error cancel, Codex compaction-summary fallback stop, Codex
  `codex_vscode` SIWC bypass, Gemini interactions `function_call.id` pairing, and Claude billing
  header/continuity alignment were incorporated while the fork's OAuth proxy override, Live
  Flow, `api-key-names`, request-timeout, provider-level proxy, RESP/TCP fixes, and compose
  defaults stayed intact.
- Merged `upstream/main` at `d7cf8b619` into `dev`: 6 commits, 66 files changed
  (+10,367 / -330) after the previous sync point `3fd0027da`. The 2 conflicted files
  (`internal/auth/codex/token.go`, `sdk/auth/credential_patch.go`) were import blocks resolved
  as the union of both sides with every module path rewritten to
  `github.com/blackhiden/CLIProxyAPI/v8`. Auto-merged upstream files that still carried the
  upstream module path were rewritten to the fork path (12 files). Upstream's credential
  `last_refresh` preservation and metadata exposure, Codex inline `input_audio` → `audio_url`
  normalization, Vertex wrapped AI Studio thought-signature sanitization, Antigravity
  systemInstruction HTML preservation, pool cooldown reset-field alignment, and multilingual
  README Crab AI sponsorship were incorporated while the fork's OAuth proxy override, Live
  Flow, `api-key-names`, request-timeout, provider-level proxy, RESP/TCP fixes, and compose
  defaults stayed intact.
- Merged `upstream/main` at `3fd0027da` into `dev`: 22 commits, 126 files changed
  (+9,872 / -1,898) after the previous sync point `41c5a7007` (`v8.1.38`). The 29 conflicted files
  were import blocks; each was resolved as the union of both sides with every module path
  rewritten to `github.com/blackhiden/CLIProxyAPI/v8`. Four imports that became unused in the
  merged code were dropped: `github.com/google/uuid` in `sdk/cliproxy/auth/selector.go` and
  `sdk/cliproxy/auth/conductor_selection.go` (upstream removed `emitSessionBindingOutcome`),
  `internal/auth/antigravity` in `internal/runtime/executor/helps/antigravity_grounding_urls.go`
  (upstream centralized account-track handling in `sdk/auth/antigravityhttp`), and
  `internal/runtime/executor/helps` in `sdk/cliproxy/service_models.go` (upstream moved model
  catalog publication into the SDK). Auto-merged upstream files that still carried the upstream
  module path were rewritten to the fork path. Upstream's centralized account-track helpers,
  Antigravity onboarding track and alias grants, plugin renewal of owned credentials, shared
  refresh-eligibility policy, injectable model catalog source with SDK publication, builtin OpenAI
  Responses registry, Claude cloaked request key order, Responses `sequence_number` renumbering,
  and v8 OAuth status `auth_id` were incorporated while the fork's OAuth proxy override, Live
  Flow, `api-key-names`, request-timeout, provider-level proxy, RESP/TCP fixes, and compose
  defaults stayed intact.
- Merged `upstream/main` at `41c5a7007` (`v8.1.38`) into `dev`: 13 commits, 112 files changed
  (+8,815 / -556) after the previous sync point `8dbe34fb5`. The 11 conflicted files were ten
  import blocks plus the `reviewedInPlaceByteWrites` entry for
  `sdk/cliproxy/session/identity.go`; each import block kept the union of both sides with the
  fork module path `github.com/blackhiden/CLIProxyAPI/v8`, and the map entry kept the fork's
  reviewed description. Auto-merged upstream files that still carried the upstream module path
  were rewritten to the fork path. Upstream's configurable Claude minimum native client version,
  Antigravity unified OAuth guards, Codex live caller scope, and upstream usage observer changes
  were incorporated while the fork's OAuth proxy override, Live Flow, `api-key-names`, and
  request-timeout behavior stayed intact.
- Merged `upstream/main` at `8dbe34fb5` (`v8.1.37`) into `dev`: 26 commits, 134 files changed
  (+8,142 / -962) after the previous sync point `fb3ba1e15`. The 13 conflicted files were import
  blocks resolved by keeping the fork module path `github.com/blackhiden/CLIProxyAPI/v8` and the
  union of upstream and fork imports; imports that became unused in the merged code
  (`sdk/proxyutil` in `cmd/fetch_devin_models`, `internal/thinking` in `claude_tool_choice.go`,
  `logrus` in `internal/signature/gemini_sanitize.go`) were dropped. Auto-merged upstream files
  that still carried the upstream module path were rewritten to the fork path. Upstream's
  Antigravity unified PKCE login and Devin API-key catalog changes were incorporated while the
  fork's OAuth proxy override, Live Flow, `api-key-names`, and request-timeout behavior stayed
  intact.
- Merged `upstream/main` at `fb3ba1e15` (`v8.1.35`) into `dev`: 24 commits, 198 files changed
  (+23,562 / -1,200) after the previous sync point `bdfbde680`. The 14 conflicted files were
  import blocks resolved by keeping the fork module path
  `github.com/blackhiden/CLIProxyAPI/v8` and the union of upstream and fork imports.
  Auto-merged upstream files that still carried the upstream module path were rewritten to the
  fork path. Recorded the reviewed scratch-buffer copy introduced by upstream's session hasher in
  `internal/util/nocopy_invariant_test.go`, and made the new error-log header parity test
  deterministic by sorting header lines before comparison.
- Merged `upstream/main` at `bdfbde680` into `dev`: 26 commits after `v8.1.32`. The 7
  conflicted files were import blocks resolved by keeping the fork module path
  `github.com/blackhiden/CLIProxyAPI/v8` and the union of upstream and fork imports.
  Auto-merged upstream files that still carried the upstream module path were rewritten to the
  fork path.
- Merged `upstream/main` at `4bcc50d0f` (`v8.1.31`) into `dev`: 58 commits, 648 files
  changed (+54,305 / -5,493) between the previous sync point `4481f7901` and the upstream
  head. The 68 conflicted files were resolved by keeping the fork module path
  `github.com/blackhiden/CLIProxyAPI/v8`, retaining upstream's new imports, and combining
  the fork's `request-timeout` fields with upstream's `cooldown-status-code` setting in
  `internal/config/sdk_config.go`. Upstream's `translatorcommon.WithClaudeTopLevelSystemItems`
  supersedes the fork's `responsesclaude.WithTopLevelSystemItems` call in
  `claude_executor_tokens.go`. Auto-merged upstream files that still carried the upstream
  module path were rewritten to the fork path.
- Merged `upstream/main` at `4481f7901` (`v8.1.25`) into `dev`: 40 commits, 2,165 files
  changed (+30,976 / -22,757) between the previous sync point `60c4f9a73` and the upstream
  head. The 32 conflicted files were resolved by keeping the fork module path
  `github.com/blackhiden/CLIProxyAPI/v8`, retaining upstream's new imports, and preserving the
  fork's `api-key-names` and `request-timeout` v8 path mappings. The fork's quota-backoff
  jitter was preserved; the upstream exact-value test now disables jitter for determinism.
  Auto-merged upstream files that still carried the upstream module path were rewritten to the
  fork path.
- Resolved the 2026-12-12 upstream sync (`60c4f9a73`) conflicts by keeping the fork module
  path `github.com/blackhiden/CLIProxyAPI/v8` and the union of upstream and fork imports.
- Resolved the active upstream merge conflicts by preserving the
  `github.com/blackhiden/CLIProxyAPI/v8` module path and combining upstream Google Ultra
  additions with existing fork OAuth proxy, configuration, and model integration code.
- Fixed Live Flow eligibility for large prompt-bearing requests. CPA now classifies
  the bounded, potentially incomplete JSON prefix instead of requiring a complete
  JSON document, so `started`/`completed` events still reach Keeper for long
  `/messages` and `/responses` requests without altering the body forwarded upstream.

---

## [v8.1.11] - 2026-12-01

### Added / changed (from upstream sync)

- **Antigravity**: align Hub 2.36.0 / aicode v1alpha protocol, control plane, and cross-tenant
  isolation; complete Hub 2.36.0 v2 parity; align OAuth, model catalogs, and protocol
  translations; validate `antigravity.aicode-endpoint-mode`, `tos-pause-window`, and
  `connection-pool.idle-conn-timeout`.
- **Copilot**: add Fusion tiers replacing the Auto model, auto model routing, home catalog
  snapshots for fusion routing, idempotent fusion tool continuations, and credential/route
  failover for auto routing.
- **Gemini / Vertex**: add `allow-vertex-signatures` for Vertex-backed relays, accept
  out-of-order parallel tool results, preserve OpenAI chat tool call IDs and strip them on
  Vertex, and skip strict function-call pairing validation on `countTokens`.
- **Claude / Codex**: stream tool call arguments incrementally in OpenAI chat completions,
  restore assistant message phases when replaying Claude text history, preserve pre-send
  classification for definite file claim failures, and classify zero-byte refresh failures as
  pre-send.
- **Sessions / management**: preserve LCP session lineage on retryable failure, stabilize
  compaction IDs, add the v8 `DELETE /routing/session-affinity` endpoint, and apply
  per-credential model aliases immediately on field patch.
- **Translators / payloads**: disambiguate colliding tool call IDs across Gemini and Claude
  paths, preserve upstream Gemini `functionCall.id`, keep unnamed Claude stream continuations
  merged, and eliminate large base64 allocation amplification.
- **Plugin host**: propagate cancellation during model stream bootstrap, reconcile stream
  delivery and post-terminal disconnect usage, and preserve per-turn caller scope for home
  dispatch.

### Upstream merge

- Merged `upstream/main` at `5a7bc0623` into `dev`: 40 commits, 420 files changed
  (+124,033 / -4,982) between the previous sync point `dbe641f28` and the upstream head.
- 48 conflicted files. 48 import-block hunks were resolved mechanically by keeping upstream's
  import list with the fork module path (`github.com/blackhiden/CLIProxyAPI/v8`); the two
  remaining code hunks kept both sides: `verificationMaxOutputTokens` alongside upstream's
  cross-account failover helpers in `conductor_execution.go`, and `SetQuotaBackoffConfig`
  alongside upstream's Antigravity TOS refresh reschedule in `conductor_cooldown.go`.
- New upstream files that imported `github.com/blackhiden/CLIProxyAPI/v8` were rewritten to
  the fork module path (110 files).

### Preserved (fork-specific)

- All 14 preservation items remain intact: RESP error on disabled management, TCP keep-alive,
  30s version-check timeout, OAuth "Do Not Use Proxy" toggle and result modal, Live Flow and
  `/live-flow/ws`, cpauk full own-event request logs, `access.api-key-names`, per-model
  credential verification, configurable request timeout, false-update-notification fix,
  direct-connection controls, fork compose image default, locale structure, and rebuilt
  management bundle.
- The OAuth proxy toggle now reaches the handlers through upstream's
  `oauthSessionProxyURLFromContext` funnel, which calls the fork's `oauthProxyOverride` first.

### Validation

- Server build and `gofmt` check passed; `go vet ./...` reports only two pre-existing upstream
  lock-copy warnings.
- Full `go test ./... -count=1 -p 4`: 111 packages pass. `sdk/cliproxy` fails only
  `TestServiceHeartbeatFailoverDoesNotDrainBlockingScope`, a timing-sensitive test that also
  fails intermittently on pristine `upstream/main` `5a7bc0623` (1 of 5 runs there, 1 of 5 runs
  here).
- Targeted preservation tests pass: RESP error contract, Live Flow hub, OAuth proxy override,
  and `access.api-key-names` v8 persistence.

---

## [v8.1.3] - 2026-11-23

### Added / changed (from upstream sync)

- **Antigravity hardening**: isolate signature cache and connection pools by credential, honor retry
  hints on capacity errors, preserve mixed native tools and signatures on empty function calls,
  normalize assistant image data URLs, validate compaction summaries, propagate Responses
  translation errors, preserve models for unknown catalogs, and normalize thinking-config aliases.
- **Gemini / Vertex**: normalize Imagen predict protocol, suppress pending filter frames on stream
  errors, default omitted tool arguments to an empty object, preserve parameterless Claude tool
  calls, and prevent premature Claude stream termination.
- **Auth and thinking**: preserve parent affinity after fork failure and stream-bootstrap attempt
  identity, retain terminal TOS violation state, disable invalid Claude budgets, clamp budgets to
  model levels for OpenAI models, and use canonical Devin thinking clamping.
- **Other upstream fixes**: preserve uncited Claude web-search text, handle uppercase object schema
  placeholders, default missing Claude tool input arguments for Codex, and add regression tests for
  the new thinking and translator behavior.

### Upstream merge

- Merged `upstream/main` at `85225381d` into `dev`: 31 commits, 73 files changed
  (+2,984 / -503). The merge commit touched 75 files (+3,395 / -622) after fork adjustments.
- Resolved two root conflicts by combining both sides: kept the upstream `sdktranslator` import in
  `antigravity_claude_request_test.go`, and restored the upstream LCP test block in
  `selector_lcp_test.go`.
- Completed the pre-existing `frontend` submodule merge of upstream `3128b0ba` into fork `12ce1139`.
  The `BaseProviderForm.tsx` conflict was resolved by combining upstream's `memberField` wrapper
  with the fork's direct-connection control and `savedProxyUrl` preservation. The final pointer is
  `3923fa80`, and `static/management.html` was rebuilt from that revision.

### Preserved (fork-specific)

- All 14 preservation items remain intact: RESP error on disabled management, TCP keep-alive, 30s
  version-check timeout, OAuth "Do Not Use Proxy" toggle and result modal, Live Flow and
  `/live-flow/ws`, cpauk full own-event request logs, `access.api-key-names`, per-model credential
  verification, configurable request timeout, false-update-notification fix, direct-connection
  controls, fork compose image default, locale structure, and rebuilt management bundle.

### Validation

- Server build and `gofmt` check passed; targeted Go tests for both conflict packages passed.
- Full `go test ./...` reports four test functions that reproduce unchanged on pristine
  `upstream/main` `85225381d`: three `TestIssue6825*` executor tests and
  `TestConvertOpenAIResponsesRequestToAntigravity_InterruptedMessageBeforeRealOutputPreservesPairingAndOrder`.
- Frontend type-check and production build passed; targeted frontend tests passed (105 pass, 0 fail).
  The full frontend suite has 14 pre-existing `dev` failures in visual-config rebase tests and no
  merge-specific regressions; locale parity passes.

---

## [v8.1.2] - 2026-11-23

### Added (from upstream sync)

- **Antigravity hardening**: route grouped models by requested thinking level; preserve stream
  filter errors across terminal frames; strip unsupported schema keywords; surface in-band
  count-token errors; preserve grounding metadata; merge tool-response follow-up turns; preserve
  signed tool continuations and user parts beside tool responses; exclude cached tokens from
  non-stream Claude input; retry credits after unauthorized and honor credential lockouts; align
  and minify upstream model requests; isolate credits state and reasoning replay keys per
  credential and subagent; emit uppercase `thinkingLevel` values; and default omitted
  `minimumCreditAmountForUsage` to zero.
- **Copilot support**: v8 OAuth support, static model lookup and published routes, native assistant
  text flattening across protocols, upstream API logging, and identity tests.
- **Registry and management UI**: Gemini 4 Neon model definition, unified Copilot/Devin published
  routes, deployment UUID validation, OAuth error rules, native provider groups and connection
  pool controls, and the provider workbench redesign in the management frontend.
- **Dependencies**: upgraded `moego` to `v0.1.0-alpha.5` and refreshed Go modules.

### Fixed (from upstream sync)

- Preserved requested Responses `include` values by upstream backend; isolated session identities
  for header-based sessions; allowed the pluginhost scheduler to fall through when `PickAuth`
  declines; guarded schema normalization passes; preserved Devin bare-Tink thought signatures on
  Responses replay; failed Antigravity OAuth when project ID discovery fails; evicted idle xAI
  websocket ID states; and fixed multiple stream/reasoning replay and tool-continuation issues.

### Upstream merge

- Merged `upstream/main` at `0d251842d` into `dev`: 56 commits, 641 files changed
  (+23,100 / -12,362). Four conflicts were resolved by combining both sides: `go.mod`/`go.sum`
  (upstream `golang.org/x/*` upgrades plus the fork's `x/oauth2 v0.37.0`), the Antigravity
  chat-completions translator import, and three frontend submodule conflicts in
  `SponsorProviderForm`, `useVisualConfig`, and `visualConfigV8.test.ts`.
- Submodule pointers advanced to `frontend` `27f2b6da` and `cpauk` `0c0864d7`; their own upstream
  merges were preserved. The frontend also includes a local usage-page CSS token fix, and
  `static/management.html` was rebuilt from that revision.

### Preserved (fork-specific)

- OAuth "Do Not Use Proxy" toggle, OAuth result modal, Live Flow feature and `/live-flow/ws`
  route, RESP error on disabled management, TCP keep-alive, 30s version-check timeout,
  `access.api-key-names` v8 mapping, per-model credential verification, configurable request
  timeout, false-update-notification fix, direct-connection control in sponsor provider forms,
  and the fork compose image default.

### Validation

- Server build passed; targeted Go suites passed for config, watcher diff, API handlers, SDK
  handlers/auth, and translators.
- Frontend targeted tests passed (120 pass, 0 fail) and `bun run type-check` passed.
- Full `go test ./...` reports four test functions that reproduce unchanged on pristine
  `upstream/main`: three `TestIssue6825*` executor tests and
  `TestConvertOpenAIResponsesRequestToAntigravity_InterruptedMessageBeforeRealOutputPreservesPairingAndOrder`.
  No merge-specific regression was observed.

---

## [v8.1.1] - 2026-11-22

### Added (from upstream sync)

- **Server identity persistence**: The server now persists a stable identity and exposes it to
  authenticated management clients through the v8 identity header/context path.
- **Copilot execution support**: Home-dispatched Copilot execution, preset-based in-memory
  catalogs, refresh handling, and model-fetch tooling were added.
- **Antigravity hardening**: Retry-After fallback, TOS pause windows, Host/custom auth headers,
  version updater lifecycle wiring, capability-hint freshness, credential filtering, and
  structured-output model matching.
- **Auth and translator fixes**: Active plugin scheduler checks in affinity lookup, mixed legacy
  provider-key normalization, terminal 401 state preservation, Devin reasoning preservation, and
  Claude native helper preservation on custom base URLs.

### Added

- **Configurable request timeout**: `requests.request-timeout` is a soft
  long-request budget that keeps SSE and non-streaming connections active before
  the first token and logs when exceeded without cancelling inference. An opt-in
  `requests.hard-request-deadline` bounds non-streaming execution and streaming
  bootstrap. Per-provider overrides are available for codex, claude, xai,
  antigravity, and devin. The management visual config exposes all three controls.

### Fixed

- **False update notification**: The management UI now opens the update modal only when the
  upstream semantic version is newer than the running server version. Differing commit hashes no
  longer report an update when the local fork is already ahead of the upstream release.
- **Upstream merge conflicts**: Combined upstream server-identity snapshot handling with the
  fork's actor audit log and configurable management ban settings; kept both upstream config-path
  conflict removal and fork API-key-name pruning; preserved the Antigravity verification thinking
  budget through the upstream payload builder; kept both CI vulnerability scanning and Solaris
  cross-build steps.
- **Media relay regression test**: Adapted the adversarial WebRTC test to the upstream
  `newMediaRelay` constructor.

### Upstream merge

- Merged `upstream/main` at `696076345` (`v8.1.0`) into `dev`: 47 commits, 728 files changed
  (+45,163 / -13,029). Nine conflicts were resolved by combining both sides.
- Merged `main` into `dev` afterward to retain the local request-timeout feature and its frontend
  pointer; three conflicts were resolved by keeping both changelog/session histories and taking
  the `main` generated management bundle.

### Preserved (fork-specific)

- OAuth "Do Not Use Proxy" toggle, OAuth result modal, Live Flow feature and `/live-flow/ws`
  route, RESP error on disabled management, TCP keep-alive, 30s version-check timeout,
  `access.api-key-names` v8 mapping, per-model credential verification, configurable request
  timeout, false-update-notification fix, and the fork compose image default. Submodule pointers
  remain `frontend` `7ecfb8a9` and `cpauk` `bfc1f5a1`.

### Validation

- Server build passed; targeted Go suites passed for config, watcher diff, API handlers, SDK
  handlers/auth, management handlers, Live Flow media, and internal API.
- Frontend targeted tests passed (80 pass, 0 fail) and `bun run type-check` passed.
- Full `go test ./...` still reports pre-existing inotify/ENOSPC failures in watcher/service
  tests; the same failures reproduce on the pre-merge `main` baseline.

---

## [v8.0.82] - 2026-11-21

### Added (from upstream sync)

- **Credential-scoped after-auth termination**: Plugins can terminate a request
  after authentication for a specific credential.
- **Antigravity credits fallback hardening**: Honor stop rules and retry limits,
  bound post-refresh credit warm-up, separate 403 probe backoff from token
  rotation, skip disabled auths, and scope synthesized `request.sessionId` per
  credential.
- **Codex model synthesis**: Synthesize a baseline model from the visible
  API-supported template and refresh the Codex client model catalog.
- **Claude advisor state handling**: Strip foreign advisor blocks after
  credential rebind and ignore Claude Code attribution blocks in reasoning
  replay.
- **Request body decoding**: Decode gzip request bodies and honor
  `Content-Encoding` on Claude routes.
- **Responses synthesis**: Synthesize unstreamed Responses messages and
  translate refusal parts with tighter completion tracking.

### Fixed

- **Auth execution parity**: Align `executeHome` and `executeHomeOnce`, stop
  credential loops on cancellation, enforce consistent cancellation and
  `Retry-After` cooldown handling, serialize request auth preparation with
  refresh locks, and publish selected auth metadata only after executable model
  checks.
- **Streaming failures**: Preserve stream headers on invalid-request bootstrap
  errors, scope retry-after annotations to the same upstream attempt, and
  capture per-attempt access tokens on failure results.
- **Model limits**: Cap Gemini 4 max completion tokens at 65536.
- **Antigravity OAuth refresh**: Align refresh transport and User-Agent.
- **Examples**: Update the moego dependency to v0.1.0-alpha.4 and refresh
  sponsor copy.

### Upstream merge

- Merged `upstream/main` at `f5c5681a8` into `dev`: 28 commits, 96 files changed
  (+13,899 / -357). No conflicts.
- Formatted six upstream Go files with `gofmt` after the merge.

### Preserved (fork-specific)

- OAuth "Do Not Use Proxy" toggle, OAuth result modal, Live Flow feature and
  `/live-flow/ws` route, RESP error on disabled management, TCP keep-alive, 30s
  version-check timeout, `access.api-key-names` v8 mapping, per-model credential
  verification, and the fork compose image default. Submodule pointers were
  unchanged.

### Documentation

- Corrected the stale fork image reference in `docs/MERGE-PRESERVATION.md` to
  `ghcr.io/blackhiden/cliproxyapi:latest`.

---

## [v8.0.81] - 2026-11-20

### Added (from upstream sync)

- **Codex session instructions**: Manage session instructions across requests and
  convert Interactions system instructions to developer messages.
- **Home-backed Codex continuity**: Enable Home-backed Codex continuity through
  the scheduler and conductor integration.
- **Gemini 4 Neon XHigh**: Add the model registry entry for Gemini 4 Neon XHigh.
- **Configurable Claude OAuth scope**: Add `oauth-include-create-api-key` to
  control the `org:create_api_key` scope during Claude OAuth logins.
- **Plugin response intercept kind**: Add an explicit `Kind` field to
  `ResponseInterceptRequest` and update plugin API usage types.
- **Antigravity maintenance**: Update Hub changelists to 2.33.0, pin unmapped
  versions, and enforce HTTP/1.1 without ALPN in model probes.

### Fixed

- **Codex tool schemas**: Strip the `uniqueItems` keyword from tool parameter
  schemas.
- **Interactions translation**: Reassemble streamed function arguments, preserve
  complete Interactions calls in Gemini streams, and preserve non-string type
  schemas when converting Gemini tools to Claude.
- **Claude OAuth refresh**: Defer OAuth token refresh during macOS maintenance
  wakes.
- **v8 configuration migration**: Emit migration warnings only when the migrated
  configuration is persisted.
- **Pluginhost tests**: Move reload test constructors out of the cgo preamble.

### Upstream merge conflicts

- `internal/config/config_v8.go`: combined the fork's `pruneV8APIKeyNames`
  preservation with upstream's `commented` archived-section tracking.
- `internal/runtime/executor/codex_websockets_executor.go`: kept upstream's
  `sdktranslator` import required by session-instruction marker handling.

### Preserved (fork-specific)

- OAuth "Do Not Use Proxy" toggle, OAuth result modal, Live Flow feature, RESP
  error on disabled management, TCP keep-alive on accepted connections, 30s
  version-check timeout, `access.api-key-names` v8 mapping, and the fork compose
  image default. The local `cpauk` submodule pointer change was left untouched
  and is not part of this release.

---

## [v8.0.80] - 2026-11-18

### Added (from upstream sync)

- **Payload replace regex and path targets**: Payload replace rules accept regular
  expressions and path targets, and now cover `system` and `developer` roles.
- **Plugin executor usage attribution**: Plugins can optionally attribute usage to a
  specific executor, and pluginhost exposes cache write TTL token counts in
  `usage.handle`.
- **GPT-6.2 Codex models**: Codex client catalog and OAuth model aliases updated for
  the GPT-6.2 model family and the matching CLI version.
- **Claude/Gemini tool result media relay**: Request translators now relay Gemini tool
  result media, convert Claude text/content/URL document blocks, extract PDF documents
  and media from Claude `tool_result` blocks, and infer PDF media types in Responses
  translators.
- **Nested `input_audio` for Codex**: OpenAI Chat to Codex translation emits nested
  `input_audio` content parts.

### Fixed

- **Antigravity Claude model verification budget**: Allocate the model's minimum
  thinking budget plus a small response allowance when verifying Antigravity
  models, preventing false incomplete-response failures on Claude thinking models.
- **Local vs upstream error logging**: Request logging separates local errors from
  upstream response bodies.
- **Upstream merge conflicts**: Resolved conflicts in
  `internal/runtime/executor/helps/usage_helpers.go` and its test by keeping
  upstream's `sdk/pluginapi` import required by plugin executor usage attribution.

### Preserved (fork-specific)

- OAuth "Do Not Use Proxy" toggle, OAuth result modal, Live Flow feature, RESP error
  on disabled management, TCP keep-alive on accepted connections, 30s version-check
  timeout, `access.api-key-names` v8 mapping, and the fork compose image default.

---
## [v8.0.48] - 2026-10-30

### Added (from upstream sync)

- **Gemini tool search item ID prefix**: Use `tsc_` item ID prefix for Gemini tool search calls.
- **Raw request body byte-range patching**: Pluginhost supports raw request body byte-range patching.
- **Pluginhost body delivery opt-out**: Allow frontend auth providers to opt out of request body delivery.
- **Response compression encoders reuse**: Reuse response compression encoders and bound zstd decompression output and window in request logging.
- **Web-search support indexing**: Model registry indices web-search support across providers.
- **WebSocket interrupt & disconnect handling**: Reject late websocket interrupts after terminal events; keep downstream websocket open on upstream Codex disconnect.
- **Private metadata filtering**: Filter private metadata in OpenAI responses and improve SSE framing recovery.
- **Vertex functionCall partialArgs**: Support Vertex streaming functionCall partialArgs conversion.
- **xAI image payload rules**: Apply payload default rules to xAI image endpoints.
- **Devin patch diagnostics**: Log apply_patch rejection diagnostics and recover complete bare patches.
- **Bare-Tink Gemini thought signatures**: Recognize Vertex bare-Tink Gemini thought signatures and scope replay.
- **LAN resolution & discovery**: Align TXT schema with discovery draft, mDNS host resolution and IP binding fallback.
- **Sponsors & Documentation**: Added Nia Live Demo and Ebb to README files.

### Fixed

- **Upstream merge conflicts**: Resolved conflicts between fork (v7 module path) and upstream (v8 module path), preserving all fork-specific features.
- **Module path consistency**: Maintained v7 module path (`github.com/router-for-me/CLIProxyAPI/v7`) across entire codebase.
- **Fork preservation**: Preserved OAuth "Do Not Use Proxy" toggle (`oauthProxyOverride`), TCP keep-alive (`enableAcceptedKeepAlive`), RESP error on disabled management, Live Flow normalization, API key name sanitization, and watcher state callback.

### Changed

- **Go version**: Updated Go version to 1.26.10 in workflows and dependency manifests.

---


## [v8.0.39] - 2026-10-22

### Added (from upstream sync)

- **SIWC OAuth integration**: Sign In With Codex OAuth support for management API, including session management, credential binding, and OAuth mutations.
- **Codex alpha search**: Use original OAuth credentials for alpha search requests, preserving authenticated search access.
- **Claude effort preservation**: Preserve standalone Claude effort configuration on Codex requests for proper reasoning level propagation.
- **Guardian credential inheritance**: Inherit parent credentials for guardian reviews to maintain authentication context.
- **Antigravity tool call isolation**: Preserve tool call replay continuity and caller isolation across Antigravity reasoning sessions.
- **Codex/Claude tool caching**: Cache tool metadata per stream in Codex chat and Claude responses to avoid rescanning per tool call.
- **CLIProxyAPIHome rebalancing**: Cluster balance management, recovery testing, release lifecycle, and cancellation handling for CLIProxyAPIHome integration.
- **Vertex OpenAPI partner models**: Support for non-Google partner and open models via Vertex AI endpoints/openapi route.
- **Chenju sponsor**: Added Chenju as project sponsor in README files.

### Fixed

- **Upstream merge conflicts**: Resolved 8 conflicts between fork (v7 module path) and upstream (v8 module path). All upstream functional changes incorporated while preserving fork-specific features.
- **Module path consistency**: Fixed 37 files with lingering v8 imports, ensuring all imports use v7 module path per fork versioning policy.
- **Build verification**: Removed unused log import from claude_executor_compaction.go to ensure clean build.

### Changed

- **Module path**: Maintained v7 module path (`github.com/router-for-me/CLIProxyAPI/v7`) across entire codebase, replacing all upstream v8 imports.
- **Sponsor updates**: Removed Fluxa Baidu AI Cloud logo, added Chenju and Xcode assets.

---

## [v8.0.35] - 2026-10-19

### Added (from upstream sync)

- **Codex web_search_call history reconciliation**: Reconciles replayed web_search_call history with tool declarations to prevent duplicate tool definitions in Codex requests.
- **Codex direct tool mode**: Advertises direct tool mode and disables responses lite for non-codex routes, improving tool invocation reliability.
- **xAI image request routing**: Preserves model prefix when routing xAI image requests through OpenAI-compatible endpoints.
- **Claude Code identity stripping**: Strips Claude Code identity headers on API keys with cloak mode set to never or uncloak.
- **Vertex partner/open models**: Supports partner and open models via endpoints/openapi route for Vertex AI.
- **Claude web search caching**: Adds Claude web search result caching and restoration for sessions, reducing redundant searches.
- **Stream preferences caching**: Caches stream preferences and tool maps per stream in Claude response translator for improved performance.
- **Antigravity expired credits recovery**: Enables expired Antigravity AI credits negative hint recovery and retry logic.
- **Plugin scheduler snapshot**: Snapshots plugin scheduler and releases host lock during executor registration for better concurrency.
- **Codex proactive refresh**: Increases Codex proactive refresh lead to 96 hours and improves rejected token handling.
- **Gemini request payload pinning**: Pins request payload and resolved tool maps per stream in OpenAI response translators.
- **Static/plugin model definitions**: Adds support for static and plugin model definitions retrieval by channel in management API.
- **Credentials write protection**: Protects credentials from unindexed deletion during incomplete or in-place file writes.
- **Safe auth record modification**: Adds safe Modify method for auth records with epoch validation and locking.
- **Gemini schema reference inlining**: Inlines local schema references in Gemini cleaners and preserves literal values.
- **Access log security**: Escapes request path in access log to prevent log injection attacks.

### Fixed

- **Upstream merge conflicts**: Resolved 27 merge conflicts between fork (v7 module path) and upstream (v8 module path). All upstream functional changes incorporated while preserving fork-specific features.
- **Fork method restoration**: Restored `NormalizeLiveFlowConfig()` and `SanitizeAPIKeyNames()` methods that were lost during conflict resolution.
- **service_lifecycle.go logic**: Preserved both fork's watcher state callback registration and upstream's mutex locking around `syncPluginModelRuntime`.

### Changed

- **Module path**: Maintained v7 module path (`github.com/router-for-me/CLIProxyAPI/v7`) across all 80+ Go files per fork versioning policy, replacing upstream v8 imports.

---

## [v8.0.31] - 2026-10-16

### Added (from upstream sync)

- **Persistent client API-key names**: Added optional `api-key-names` metadata for legacy configuration and `access.api-key-names` for v8 configuration. Names are limited to configured client keys, survive reloads and restarts, are returned by the authenticated API-key management endpoints, and do not affect request authentication.

- **Live Flow lifecycle events (FORK-ONLY)**: Root `/live-flow/ws` now publishes a metadata-only `started` event before an HTTP request or WebSocket turn executes and a matching `completed` event with final status and latency afterwards. WebSocket turn IDs are made unique per connection turn. This lets dashboards show long-running in-flight requests rather than waiting for completion, while preserving the no-prompts/no-bodies/no-credentials contract.

- **Live Flow large-prompt model accuracy (FORK-ONLY)**: The root body sniffer now inspects a bounded leading prefix while replaying the complete original body to the real request handler. A large prompt with an early model such as `kr/claude-sonnet-4.5` therefore retains that requested/routed model in Live Flow instead of being mislabeled with the registry's first OpenAI fallback model.

- **Live Flow generation filter (FORK-ONLY)**: Root Live Flow now ignores authentication, token refresh, management, and model-less background traffic. `/chat/completions` remains eligible, while all other HTTP routes and WebSocket turns require prompt-bearing input (`prompt`, `messages`, `input`, or `contents`) before publishing lifecycle metadata.

- **Live Flow feature persistence (FORK-ONLY)**: Made the Live Flow feature merge-resilient by renaming to fork-specific namespace `cpa-fork-liveflow`. Added `CPAForkLiveFlowEnabled` config field, `NormalizeLiveFlowConfig()` for backward compatibility with legacy `flow-visualization-enabled` key, FORK-ONLY markers in all Live Flow files, comprehensive merge preservation documentation in `docs/MERGE-PRESERVATION-fork-fixes.md` (item 10 and section 3.10), and `TestLiveFlowFeaturePersistence` test that fails if the feature is removed by upstream merges.

- **cpauk full own-event request-log persistence (FORK-ONLY)**: API-key viewers retain every request-log section for events they own when cpauk's `CPA_REQUEST_LOG_ACCESS_ENABLED=true`. The cpauk route carries a `FORK-ONLY` invariant, `TestAPIKeyViewerRequestLogFullContentPersistence` checks all returned section titles and content, and both root and submodule merge-preservation guides describe the required ownership and access-gate boundary.

### Changed

- **Config keys**: Renamed `flow-visualization-enabled` to `cpa-fork-liveflow-enabled` (legacy key still supported for backward compatibility).
- **Documentation**: Updated `docs/internals-overview.md`, `frontend/docs/management-api.md`, `config.example.yaml`, and `config.yaml` to reference the new fork-specific config key with FORK-ONLY markers.

---

## [v7.3.22-arsydoni4326-alt]

### Fixed

- **Upstream merge (`upstream/main` @ `acdace93` → `d33f63f8`)**: Merged 10 new upstream commits including UUIDv7 request ID generation, Home credential capabilities and quota APIs, Codex subscription plan type extraction and persistence, Claude MCP alias remapping in tool_addition/tool_removal blocks, Codex empty function call arguments normalization in responses requests, config v8 migration preservation of unknown nested fields as comments, OpenAI routed home model compatibility options, and Codex resolved compat for multi-agent v2. All fork-specific features preserved per `MERGE-PRESERVATION-fork-fixes.md`.

### Changed

- **Module path**: All new test files from upstream (codex_executor_auth_test.go, openai_compat_home_options_test.go, codex_auth_record_test.go, home_v8_model_capabilities_test.go, quota.go, quota_test.go) had their imports corrected from `v8` to `v7` per fork module path policy.
- **`cpauk` submodule**: Updated to commit `6737f27b`.

## [v7.3.21-arsydoni4326-alt]

### Fixed

- **Upstream merge (`upstream/main` @ `63f06a93` → `develop`)**: Merged 30 new upstream commits (63f06a93..acdace93) including the v8 configuration migration (v8 layout with `config-version: 8`, `server`/`management`/`access`/`routing`/`requests`/`oauth`/`multimedia`/`observability` sections, legacy→v8 translation layer, and `/v8/management` routes), bonded-interface discovery support, Gemini thought-signature preservation in interactions translation, SSE trailing-newline fixes, xAI image `quality` parameter support, web search tool cleanup, pluginhost disabled-state preservation, Devin model aggregation/UID normalization, Codex service tier support, Claude tool-result adjacency for Antigravity, thinking baseline/effort logging, auth invalid_grant backoff and capability preservation, and Claude cloaking-by-default for direct Messages OAuth requests. All fork-specific features preserved per `MERGE-PRESERVATION-fork-fixes.md`.

### Changed

- **Module path**: The fork remains on `github.com/router-for-me/CLIProxyAPI/v7` (upstream migrated to `v8`); all merged imports were reverted to the `v7` path so the fork's `v7.x.y-arsydoni4326-alt` versioning and Go module contract stay consistent.
- **`config.example.yaml`**: Rebuilt on the upstream v8 layout. Fork-specific management options (`audit-log-enabled`, `max-failed-attempts`, `ban-duration`) are documented under `management`; fork-only options without a v8 counterpart (`flow-visualization-enabled`, `quota-backoff`) are documented in the legacy compatibility notes.
- **`internal/config/config_types.go`**: Kept the fork's `MaxFailedAttempts`/`BanDuration` fields and `QuotaBackoffConfig` type alongside upstream's new `BaseURL` field on `RemoteManagement`.

## [v7.3.20-arsydoni4326-alt]

### Fixed

- **Release workflow (`.github/workflows/release.yaml`)**: Fixed `HTTP 422: Validation Failed ... body is too long (maximum is 125000 characters)` when creating/editing GitHub releases. The combined release body (asset notes + changelog + auto-generated notes) is now hard-capped at 120,000 characters; oversized bodies are truncated at a line boundary and a note linking to the full changelog is appended, so the changelog plus note always fit within GitHub's limit.

### Changed

- **`.github/workflows/docker-image.yml`**: Removed the Docker image workflow.
- **`cpauk` submodule**: Bumped to `edc4d1c4` (brings in `v1.16.3-arsydoni4326-alt`).

## [v7.2.165-arsydoni4326-alt]

### Fixed

- **Upstream merge (`upstream/main` @ `c404af96` → `develop`)**: Merged 18 new upstream commits (c404af96..9bdde54b) including XAI response sanitization with resolved thinking support, native Codex ChatGPT routing hints, Claude 2.1.280 fingerprint/thinking visibility alignment, Claude tool name sanitization with fallback schema injection, thought signature handling, stream rewrite log noise reduction, Antigravity `Session_id` header replay support, Devin Grok model `owned_by` fixes, connection close on stop with state guards, request context lifetime fixes, read-only interceptor body cloning avoidance, session extraction performance (no large payload rescans), and client id header/subscription metadata fixes. All fork-specific features preserved per `MERGE-PRESERVATION-fork-fixes.md`; no conflicts required manual resolution.

### Changed

- **`sdk/cliproxy/auth/conductor_cooldown.go`**: Upstream now honors `RetryAfter` from upstream responses for model-support and 404 errors (fork's configurable backoff preserved).

## [v7.2.164-arsydoni4326-alt]

### Fixed

- **Upstream merge resolved (`upstream/main` @ `c404af96` → `develop`)**: Merged 10 new upstream commits (c404af96..580df95a) including auth priority preservation, Claude text block merging, MetaMint subscription metadata, pluginhost HTTP bridge, credential-scoped quota isolation, Gemini $ref stringification, usage trace IDs, log collision fixes, Devin model updates, and Antigravity tool ID sanitization. All fork-specific features preserved per `MERGE-PRESERVATION-fork-fixes.md`.
- **Test flakiness in credential-scoped cooldown tests**: Added `withDeterministicBackoff()` to disable jitter in new upstream tests that expected hardcoded cooldown values.

### Changed

- **`nextQuotaCooldown`**: Updated to use configurable base/max/jitter from `QuotaBackoffConfig` (fork feature preserved).

## [v7.2.163-arsydoni4326-alt]

### Fixed

- **Upstream merge conflict resolved (`upstream/main` @ `a5ab6952` → `develop`)**: The in-progress merge (Kimi.ai OAuth/domain support, Codex session steering, LCP compaction/fork lineage, context compaction metadata) had 7 files with unresolved conflicts:
  - `internal/api/handlers/management/auth_files_provider_oauth.go`, `internal/auth/kimi/kimi.go`: **both sides kept** — the fork's per-request OAuth proxy override (`NewKimiAuthWithProxyURL`, "Do Not Use Proxy" toggle) was combined with upstream's kimi.ai domain support via a new `NewKimiAuthWithDomainAndProxyURL(cfg, domain, proxyURL)` constructor. Both features remain fully functional.
  - `sdk/cliproxy/auth/selector.go`, `sdk/cliproxy/session/info.go`, `sdk/cliproxy/session/lcp.go`, `sdk/cliproxy/auth/selector_lcp_test.go`, `sdk/cliproxy/session/lcp_test.go`: upstream's side is a verified superset of the fork's divergent session-affinity/LCP rewrite (fork's rolling-prefix session-ID derivation, `nowFunc` mockable clock build fix, compaction handling, and fork-lineage features all exist upstream with extended signatures; upstream additionally adds fork/compaction/subagent lineage metadata, tail fingerprints, environment digest, and monotonic access generations). Auto-merged regions that would have mixed the two divergent implementations were aligned to upstream's coherent version.
- **Merge-regression fix in session affinity**: The auto-merge initially produced a mix of fork-era and upstream session-affinity code that broke 3 upstream tests (`TestSessionAffinityCodexForkWithBothSessionAndThreadIDs`, `TestSessionAffinityCodexForkWithSessionIdHeaderAndBodyThreadId`, `TestSessionAffinityNestedMetadataForkedFromThreadID`) by collapsing child-fork sessions onto their parents. Resolved by taking upstream's coherent implementation, which retains the fork-era feature set and passes all tests.

### Verified

- `go build -o test-output ./cmd/server` succeeds; `gofmt` clean on all touched files.
- `go test ./sdk/cliproxy/auth/... ./sdk/cliproxy/session/... ./internal/auth/kimi/... ./internal/api/handlers/management/... -count=1` passes (full-suite log recorded in `session.md`).

## [v7.2.162-arsydoni4326-alt]

### Fixed

- **Backend upstream merge conflict resolved (`upstream/main` → `bugfix/upstream-use-loopback-callback`)**: The in-progress merge of `upstream/main` (Devin follow-ups, loopback OAuth callback, plugin quota providers, Codex native fidelity) had 1 unresolved conflict in `sdk/api/handlers/openai/openai_responses_websocket.go`. Resolution kept **both** sides:
  - **Imports**: the fork's `internal/logging` (used by the live-flow observer mirroring) and upstream's `internal/util` (used by `IsCodexResponsesLiteRequest` for Codex native-fidelity detection) are both present. The merged file body already contained both features, so no feature was dropped or altered.
- **Project documentation gaps**: created the missing required root documents `CONTRIBUTING.md`, `ROADMAP.md`, `SPECIFICATION.md`, and `ARCHITECTURE.md` (none existed in git history). Content reflects the current architecture and workflow from `AGENTS.md` and `docs/`.

### Verified

- `go build -o test-output ./cmd/server` succeeds; `gofmt` clean on touched files; `go vet` clean on `sdk/api/handlers/openai/`.
- `go test ./sdk/api/handlers/... -count=1` passes (includes the websocket and forward-handler tests covering both the flow-observer mirroring and the native-fidelity path).

## [v7.2.161-arsydoni4326-alt]

### Fixed

- **Frontend submodule upstream merge completed**: The in-progress merge of `upstream/main` into `frontend` (`feature/enhance-devin-quota-fetcher` branch) had 6 unresolved conflicts, all in fork-preservation-sensitive files (`docs/MERGE-PRESERVATION-fork-fixes.md` items 5 and 8). Resolution:
  - `src/services/api/oauth.ts` and `src/pages/OAuthPage.tsx`: `startAuth` now accepts **both** the fork's `{ noProxy }` option and upstream's `AbortSignal` argument (in either position), so the **"Do Not Use Proxy" toggle (fork feature, default checked) keeps working** while Devin OAuth requests remain abortable per upstream's cancellation contract.
  - `src/i18n/locales/{en,ru,zh-CN,zh-TW}.json`: kept **both** sides — the fork's `auth_login.do_not_use_proxy` / `do_not_use_proxy_hint` keys and upstream's `devin_oauth_*` / `devin_callback_*` keys.
- **Pre-existing test failure re-confirmed as environmental (not a regression)**: `tests/updateNotification.test.ts` "renders the current and available upstream versions with repository links" fails under `bun test` because bun does not provide browser globals (`localStorage`, `window`) used by `secureStorage`; verified identical failure on the pre-merge commit `87fbf06`.

### Added

- **Upstream frontend features brought in by the merge**: Devin OAuth login flow (session cancel, callback submission, request cancellation), Devin quota fetcher with session-specific request pools, auth-file cooldown section UI, and accompanying tests (`tests/devin*.test.ts`, `tests/oauthRequestCancellation.test.ts`, `tests/authFileCooldowns.test.ts`).

### Changed

- **Static management asset**: `static/management.html` rebuilt from the merged frontend (bundle date 2026-09-14) via the documented /tmp build recipe (repo-local `frontend/node_modules` is root-owned; see `session.md`). Verified the bundle contains both `do_not_use_proxy` and `devin_oauth` strings.

## [v7.2.160-arsydoni4326-alt]
## [v7.2.160-arsydoni4326-alt]

### Added

- **OAuth "Do Not Use Proxy" toggle (fork feature)**: The management UI OAuth page gains a **"Do Not Use Proxy"** checkbox, **checked by default**. When checked, OAuth/device-code logins (Codex, Anthropic/Claude, Antigravity, Kimi, xAI/Grok) connect directly, bypassing both the configured `proxy-url` and environment proxies; unchecking restores the configured proxy for the login. The UI sends `no_proxy=true` per request on the `{provider}-auth-url` endpoints, and the Go handlers (`internal/api/handlers/management/auth_files_provider_oauth.go`) build each provider's auth service with the `"direct"` proxy override, so toggling takes effect on the next login **without restarting the service**. Frontend changes live in the `frontend` submodule (`src/pages/OAuthPage.tsx`, `src/services/api/oauth.ts`, `src/pages/OAuthPage.module.scss`, locale files) and the served `static/management.html` was rebuilt. This feature is protected across upstream merges by item 8 of `docs/MERGE-PRESERVATION-fork-fixes.md`.

### Fixed

- **Compose deployments ran the upstream image**: `docker-compose.yml` and `docker-compose.cluster.yml` set `pull_policy: always` but defaulted to the upstream image `eceasy/cli-proxy-api:latest`, so `docker compose up -d` on this fork ran a CPA build without any of the fork-specific fixes (`docs/MERGE-PRESERVATION-fork-fixes.md` items 1–6). The default is now `${CLI_PROXY_IMAGE:-ghcr.io/arsydoni4326-alt/cliproxyapi:latest}`, which is built from this repository's `Dockerfile`; set `CLI_PROXY_IMAGE=eceasy/cli-proxy-api:latest` to run upstream, or run `docker compose up -d --build` to build locally. Recreate (do not just restart) the container after changing the image. This is a deployment defect, separate from the intermittent bidirectional resets diagnosed on 2026-09-13 (see §7 of the fork-fixes document).

### Changed

- **Documentation**: `docs/MERGE-PRESERVATION-fork-fixes.md` gained item 7 plus §3.7 (compose image contract), a compose check in the §4 merge checklist, and §7 with §7.1 "Reading the CPA-side log" — the image/version check, a direct RESP `PING` probe with expected replies, and the tcpdump/firewall/conntrack checks used to localize resets that both ends observe.

## [v7.2.159-arsydoni4326-alt]

> **Fork-specific changes.** The entries below are local changes on top of
> upstream `router-for-me/CLIProxyAPI`. See
> [`docs/MERGE-PRESERVATION-fork-fixes.md`](docs/MERGE-PRESERVATION-fork-fixes.md)
> for the merge-conflict-resolution guide that keeps them alive across upstream
> merges.

### Fixed

- **Usage keeper connection resets (`connection reset by peer`)**: Two changes:
  - The Redis usage-protocol handler (`internal/api/redis_queue_protocol.go`) now replies with a proper RESP error (`ERR remote management disabled`) before closing a connection when management routes are disabled, instead of closing abruptly. Clients (e.g. `cpa-usage-keeper`) previously received a TCP RST on their pending `AUTH`/`SUBSCRIBE` read and surfaced it as `read redis subscribe auth response: read: connection reset by peer`.
  - Accepted connections now enable TCP keep-alive (`internal/api/protocol_multiplexer.go`, idle 30s / interval 15s / count 6). Long-lived idle connections (Redis usage subscriptions, streaming HTTP responses) through NAT/overlay middleboxes (e.g. CGNAT/Tailscale addresses) were silently dropped because the mappings expired. No request timeouts were introduced — this only enables keep-alive probes.
  - `TestRedisProtocol_ManagementDisabled_RejectsConnection` was updated to pin the new graceful error contract.
- **Management center raw i18n keys** (`system_info.title`, `footer.version`, `system_info.version_check_error`, etc. displayed as raw keys): Fixed in the `frontend` submodule. Locale files nested `system_info`, `footer`, `notification`, `language`, `theme`, `sidebar`, `plugin_management`, `plugin_resource`, `plugin_store`, `providersPage`, and `quota_management` under `config_management.*` while components reference them at top level; `en.json` and `ru.json` additionally lacked the full `system_info` block. All four locale files were restructured to top level and missing keys were filled in; the served `static/management.html` was rebuilt from the corrected sources. **Note:** this fix lives in the submodule (`arsydoni4326-alt/Cli-Proxy-API-Management-Center`); the submodule pointer must be kept in sync. Do not "fix" this by moving component keys under `config_management.*`.
- **Version-check `context deadline exceeded`**: The management version-check HTTP client (`internal/api/handlers/management/config_basic.go`) timeout was raised from 10s to 30s. The endpoint (`https://api.github.com/repos/arsydoni4326-alt/CLIProxyAPI/releases/latest`) is correct; the timeout was simply too short for slow links.

### Changed

- **Static management asset**: `static/management.html` regenerated from the frontend build that includes the i18n fix (bundle date 2026-09-12). It is a build artifact refreshed from `frontend/dist/index.html`, not an independent source.

---

## [v7.2.158-arsydoni4326-alt]

### Added

- **Codex model-level cooling**: New configuration option `codex.model-level-cooling` that enables per-model quota cooldown instead of credential-level cooldown. When enabled, hitting a usage limit on one Codex model only cools down that specific model, allowing sibling models to continue working.
- **RapidProxy sponsor**: Added RapidProxy as a new sponsor in README files (English, Chinese, Japanese).
- **New test coverage**: Comprehensive tests for Codex quota failover behavior, Claude executor cloaking, auth conductor cooldown/selection logic, and model registry safety.

### Changed

- **Sponsor list**: Removed RunAPI from README sponsor tables in all language versions.
- **Config defaults**: Updated `config.example.yaml` with refined retry and cooldown settings including `request-retry`, `max-retry-credentials`, `max-retry-interval`, and quota backoff configuration.
- **Claude executor cloaking**: Improved cloaking logic for Claude Code requests including better fingerprint computation and billing header generation.
- **Codex executor**: Added model-level cooling support and improved terminal error handling for quota-related failures.
- **SDK auth conductor**: Enhanced auth lifecycle management, cooldown state persistence, session affinity lookups, and result policy application.
- **Model registry**: Improved model registration, capability tracking, and availability caching.
- **Client error handling**: Added better classification for upstream request faults including `IsItemNotPersisted` detection for responses with `store: false`.

### Fixed

- **Build failure in MerklePrefixMatcher**: Fixed compilation error in LCP session lookup where `m.now()` method was undefined; replaced with direct `time.Now()` call.
- **Build failure in WatcherWrapper**: Added missing `running` field to `WatcherWrapper` struct and implemented `Running()` method in internal watcher to expose running state.
- **Codex quota behavior**: Terminal quota errors now properly cool down the affected account and fail over to alternative credentials. Model-level cooling ensures sibling models are not affected by quota limits on a single model.
- **Auth refresh and persistence**: Improved handling of auth state updates, metadata merging, and refresh scheduling.

---

## [Previous Versions]

> Older changelog entries would appear here once established.
