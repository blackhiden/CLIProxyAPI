# Merge Preservation — Fork-Specific Fixes

> **Purpose of this document:** these changes are *local* to the
> `arsydoni4326-alt/CLIProxyAPI` fork and are **not** part of upstream
> `router-for-me/CLIProxyAPI`. When merging upstream into this fork, a naive
> merge can silently drop or revert them — either because upstream modified the
> same lines (conflict resolved the wrong way) or because the change lives in a
> generated/submodule file that gets overwritten. This document tells you (and
> any AI agent performing the merge) exactly what to preserve, where it lives,
> how to verify it survived, and how to restore it if it was lost.
>
> **Rule for merges:** when a conflict touches any file listed in §2, resolve in
> favor of the fork behavior described in §3 unless upstream explicitly
> implements the same behavior — in that case, prefer upstream and delete the
> fork-specific patch, then update this document.

- **Documented:** 2026-09-12
- **Applies to:** fork `develop` branch, post-`v7.2.158-arsydoni4326-alt`
- **Related changelog:** `CHANGELOG.md` section `[Unreleased]`

---

## 1. Change Inventory (quick reference)

| # | Change | File(s) | Type | Loss mode |
|---|--------|---------|------|-----------|
| 1 | RESP error before close when management disabled | `internal/api/redis_queue_protocol.go` | Go source | conflict resolution reverts to abrupt `return` |
| 2 | TCP keep-alive on accepted connections | `internal/api/protocol_multiplexer.go` | Go source | conflict resolution drops `enableAcceptedKeepAlive(conn)` call / helper |
| 3 | Version-check HTTP client timeout 30s | `internal/api/handlers/management/config_basic.go` | Go source | conflict resolution reverts to `10 * time.Second` |
| 4 | Updated redis-protocol integration test | `internal/api/redis_queue_protocol_integration_test.go` | Go test | conflict restores old abrupt-close assertions |
| 5 | Locale files restructured to top-level sections | `frontend/src/i18n/locales/{en,zh-CN,zh-TW,ru}.json` | Submodule content | submodule pointer overwrite / upstream submodule merge |
| 6 | Rebuilt static management bundle | `static/management.html` | Generated artifact | stale artifact shipped by upstream replaces it |
| 7 | Compose defaults to the fork image | `docker-compose.yml`, `docker-compose.cluster.yml` | Deployment config | upstream merge restores `eceasy/cli-proxy-api:latest`, so deployments silently lose items 1–6 |
| 8 | OAuth "Do Not Use Proxy" toggle (default checked) | `internal/api/handlers/management/auth_files_provider_oauth.go`, `internal/api/handlers/management/auth_files_v8.go`, `internal/api/handlers/management/auth_files.go`, `internal/auth/kimi/kimi.go`, `internal/api/handlers/management/oauth_no_proxy_test.go`, `frontend/src/pages/OAuthPage.tsx`, `frontend/src/services/api/oauth.ts`, `frontend/src/pages/OAuthPage.module.scss`, `frontend/src/i18n/locales/{en,zh-CN,zh-TW,ru}.json`, `static/management.html` | Go source + Submodule content + Generated artifact | conflict resolution reverts handlers to `New*Auth(cfg)`; drops the `oauthProxyOverride` call from `oauthSessionProxyURLFromContext`; submodule pointer overwrite; stale upstream bundle replaces the checkbox |
| 9 | OAuth results shown as a manually-dismissed modal (not toasts) | `frontend/src/components/common/OAuthResultModal.tsx`, `frontend/src/pages/OAuthPage.tsx`, `frontend/src/styles/components.scss`, `frontend/tests/oauthResultModal.test.ts` | Submodule content | conflict resolution restores `showNotification(...)` calls; submodule pointer overwrite; stale upstream bundle replaces the modal |
| 10 | **Live Flow feature (persistent)** | `internal/api/flowviz.go`, `internal/api/flowviz_test.go`, `internal/api/flowviz_bench_test.go`, `internal/api/flowviz_conversation_recovery_test.go`, `internal/api/server.go`, `internal/config/config.go`, `internal/config/config_normalization.go`, `internal/config/config_load.go`, `config.yaml`, `config.example.yaml` | Go source + Config | conflict resolution removes feature; upstream removes flowviz files; config key renamed/removed |
| 11 | **cpauk full own-event request logs (persistent)** | `cpauk/internal/api/key_viewer_request_events.go`, `cpauk/internal/api/test/key_viewer_request_events_test.go`, `cpauk/docs/MERGE-PRESERVATION.md`, `cpauk/docs/{SPECIFICATION,CONFIGURATION}.md` | Submodule code + tests + docs | submodule pointer update or upstream merge restores request-log redaction |
| 12 | **Client API-key names (`access.api-key-names`) persistence across v8 configuration** | `internal/config/config_v8.go`, `internal/config/api_key_names_test.go` | Go source + test | upstream merge drops `{"api-key-names", "access.api-key-names"}` from `buildV8Paths()` or drops `pruneV8APIKeyNames`; config validation rejects access section with `field access not found in type config.legacyConfig` |
| 13 | **Per-model credential verification in the auth-files models modal** | `frontend/src/features/authFiles/{AuthFilesPage.tsx,components/AuthFileModelsModal.tsx,components/AuthFileModelsModal.module.scss,hooks/useAuthFilesModels.ts}`, `frontend/src/services/api/authFiles.ts`, `frontend/src/i18n/locales/{en,zh-CN,zh-TW,ru,vi,ko,tr}.json`, `frontend/tests/managementV8Api.test.ts`, `static/management.html` | Frontend submodule + generated artifact | frontend pointer overwritten, modal/client changes lost in submodule merge, or stale `static/management.html` deployed |
| 14 | **Configurable request timeout (soft long-request budget)** | `internal/config/sdk_config.go`, `internal/config/config_v8.go`, `internal/watcher/diff/config_diff.go`, `sdk/api/handlers/{handlers.go,handlers_execution.go,stream_forwarder.go}`, `frontend/src/features/config/*`, `frontend/src/hooks/useVisualConfig.ts`, `frontend/src/i18n/locales/*.json`, `config.example.yaml`, `static/management.html` | Go source + Submodule content + Generated artifact + Config | upstream merge drops the `buildV8Paths()` entries, reverts handler helpers to ignore the budget, removes the UI fields, or replaces `config.example.yaml` with a version lacking the documented keys |
| 15 | **Fork-kept legacy `/v0/management` routes (hybrid surface after upstream retirement)** | `internal/api/server_management.go`, `internal/api/server_keeper_contract_test.go`, `internal/api/server_management_v8_plugin_routes_test.go`, `internal/api/server_management_identity_test.go`, `internal/api/server_test.go`, `docs/management-api-v8.md` | Go source + tests + docs | upstream merge restores the plugin-only v0 route table or drops the fork block that re-registers the keeper/status endpoints, so cpauk/cpa-usage-keeper and the fork status panels get 404 |

---

### 3.13 Per-model credential verification (item 13)

The auth-files Models modal has a **Test Model** action for each model. The
frontend calls the existing `POST /v8/management/credentials/verify` endpoint
with the selected credential filename and the row's exact model ID. The
backend runs an isolated minimal inference pinned to that credential; this is a
live upstream request and can consume quota. Results are transient modal state.

**Files to preserve:**

- Frontend sources and seven locale catalogs listed in item 13 inside the
  `frontend/` submodule.
- `static/management.html`, rebuilt from the corresponding frontend revision.
- Root `docs/MERGE-PRESERVATION.md` entry and the frontend API contract test.

**Loss modes:** A merge may reset the `frontend/` gitlink, resolve an upstream
submodule conflict to a revision without the modal action, or take an old
generated `static/management.html`. Any can remove the UI while the v8 endpoint
continues to exist.

**Verify after merge:**

```bash
git -C frontend grep -n 'model_test_action' -- src/features/authFiles src/i18n/locales
grep -o 'Test Model' static/management.html | head
cd frontend && bun test tests/managementV8Api.test.ts && bun run type-check && bun run build
cd .. && go test ./internal/api/handlers/management ./sdk/cliproxy/auth
```

Confirm the modal sends `{ "name": "<selected credential filename>",
"model": "<exact displayed model id>" }`, that clicking Test Model does not
copy the row's model ID, and that success/failure badges and the sanitized
failure detail are present. Do not replace the v8 verifier with load-balanced
inference or add a v0 endpoint. No verification result is persisted.

---

## 2. How each change can be lost in a merge

### 2.1 Direct conflict (Go sources, items 1–4)

Upstream owns these files too. If upstream edits
`redis_queue_protocol.go`, `protocol_multiplexer.go`, or `config_basic.go`
near the patched lines, `git merge` raises conflicts. The dangerous failure
mode is **not** the conflict itself but resolving it with `--theirs`/checkout of
the upstream side "to take upstream cleanly".

### 2.2 Submodule pointer (item 5)

The `frontend/` directory is a git submodule pointing at
`arsydoni4326-alt/Cli-Proxy-API-Management-Center`. The locale fix exists as
**commits inside the submodule repo**, not in this repo. A merge that moves the
submodule pointer (e.g. upstream bumps it, or a merge tool resets `frontend` to
upstream's recorded SHA) silently replaces the whole frontend tree, including
the locale fix.

### 2.3 Generated artifact (item 6)

`static/management.html` is checked in but is a build product of the frontend.
Upstream ships its own `management.html`; a merge that takes upstream's copy
reintroduces the stale translations (raw `system_info.*` keys rendered in the
UI) even though the source fix in the submodule is intact.

### 2.4 Cross-cutting feature (item 8 — OAuth "Do Not Use Proxy")

Item 8 spans all three loss modes at once:

1. **Go handlers**: upstream may refactor `Request*Token` in
   `internal/api/handlers/management/auth_files_provider_oauth.go` or the
   `newCodexOAuthService` factory in `internal/api/handlers/management/auth_files.go`.
   A conflict resolved with the upstream side silently restores
   `claude.NewClaudeAuth(h.cfg)` / `newCodexOAuthService(h.cfg)` style calls, i.e.
   OAuth logins always use the configured proxy again.
2. **Submodule**: the checkbox lives in
   `frontend/src/pages/OAuthPage.tsx` + `frontend/src/services/api/oauth.ts` inside
   `arsydoni4326-alt/Cli-Proxy-API-Management-Center`. A merge that moves the
   submodule pointer replaces the whole frontend tree, dropping the checkbox.
3. **Generated artifact**: upstream's `static/management.html` does not contain the
   checkbox, so a merge taking upstream's bundle removes the feature from the UI
   even if the sources survived.

---

## 3. The exact behaviors to preserve (with verification)

### 3.1 RESP error before close (item 1)

**File:** `internal/api/redis_queue_protocol.go`, in
`(*Server).handleRedisConnection`, top of the `for` loop.

**Required code:**

```go
for {
    if !s.managementRoutesEnabled.Load() {
        // Reply with a proper Redis error before closing so clients (e.g.
        // cpa-usage-keeper) get a meaningful message instead of a TCP RST
        // ("connection reset by peer") on their pending AUTH/SUBSCRIBE read.
        _ = writeRedisError(writer, "ERR remote management disabled")
        _ = writer.Flush()
        return
    }
    // ...
```

**Anti-pattern to reject:** a bare

```go
for {
    if !s.managementRoutesEnabled.Load() {
        return
    }
```

**Verify after merge:**

```bash
grep -n 'ERR remote management disabled' internal/api/redis_queue_protocol.go
go test ./internal/api/ -run TestRedisProtocol_ManagementDisabled_RejectsConnection -count=1
```

The test must pass. If the test now asserts "connection closed without any
response", the old test was restored by the merge — reapply item 4.

### 3.2 cpauk full own-event request logs (item 11)

**Scope:** the `cpauk` submodule. Its API-key viewer route
`GET /api/v1/key-events/:id/request-log` must return every CPA log section for
the event owner when `CPA_REQUEST_LOG_ACCESS_ENABLED=true`. It must not restore
`redactRequestLogForKeyViewer` or another filtering step after ownership
verification.

**Required security boundary:** authenticated viewers receive full logs only
for events owned by their API key. Cross-key access stays `404`; disabled
request-log access stays `403`.

**Verify after a root or submodule merge:**

```bash
cd cpauk
grep -n 'FORK-ONLY: The owning API-key viewer receives every request-log section' internal/api/key_viewer_request_events.go
go test ./internal/api/test/ -run 'TestAPIKeyViewerRequestLogFullContentPersistence|TestAPIKeyViewerRequestLogRejectsCrossKeyAccess|TestAPIKeyViewerRequestLogRejectsDisabledAccess' -count=1
```

The test compares every returned log section with its original content. A
restored redaction policy must fail this test. The submodule-local guide is
[`cpauk/docs/MERGE-PRESERVATION.md`](../cpauk/docs/MERGE-PRESERVATION.md).

### 3.3 TCP keep-alive on accepted connections (item 2)

**File:** `internal/api/protocol_multiplexer.go`.

**Required code:**

```go
// acceptedKeepAliveConfig keeps NAT/overlay middleboxes from silently dropping
// idle long-lived connections (redis usage subscriptions, streaming responses).
var acceptedKeepAliveConfig = net.KeepAliveConfig{
    Enable:   true,
    Idle:     30 * time.Second,
    Interval: 15 * time.Second,
    Count:    6,
}

// enableAcceptedKeepAlive turns on TCP keep-alive probes for an accepted
// connection; failures are non-fatal and only logged.
func enableAcceptedKeepAlive(conn net.Conn) {
    if tcp, ok := conn.(*net.TCPConn); ok {
        if err := tcp.SetKeepAliveConfig(acceptedKeepAliveConfig); err != nil {
            log.Debugf("failed to enable TCP keep-alive: %v", err)
        }
    }
}
```

and, as the **first statement** of `routeMuxConnection`:

```go
func (s *Server) routeMuxConnection(conn net.Conn, httpListener *muxListener) {
    enableAcceptedKeepAlive(conn)
    // ...
```

**Anti-patterns to reject:** the helper existing but the call missing from
`routeMuxConnection` (silent dead code after a bad conflict resolution), or the
helper deleted entirely.

**Verify after merge:**

```bash
grep -n 'enableAcceptedKeepAlive' internal/api/protocol_multiplexer.go   # expect 3 hits: doc comment, definition, call in routeMuxConnection
go build -o /tmp/test-output ./cmd/server && rm /tmp/test-output
```

### 3.3 Version-check timeout 30s (item 3)

**File:** `internal/api/handlers/management/config_basic.go`, in
`(*Handler).GetLatestVersion`.

**Required code:**

```go
client := &http.Client{Timeout: 30 * time.Second}
```

**Anti-pattern to reject:** `Timeout: 10 * time.Second`.

**Verify after merge:**

```bash
grep -n 'http.Client{Timeout: 30' internal/api/handlers/management/config_basic.go
```

### 3.4 Integration test contract (item 4)

**File:** `internal/api/redis_queue_protocol_integration_test.go`,
`TestRedisProtocol_ManagementDisabled_RejectsConnection`.

**Required behavior:** the test reads a RESP error line and expects exactly
`ERR remote management disabled`, then asserts the connection is closed. It
must **not** assert "connection closed without any response".

**Verify after merge:**

```bash
grep -n 'remote management disabled' internal/api/redis_queue_protocol_integration_test.go
```

### 3.5 Frontend locale structure (item 5 — submodule)

**Where the fix lives:** inside the submodule
`arsydoni4326-alt/Cli-Proxy-API-Management-Center`, in
`src/i18n/locales/{en,zh-CN,zh-TW,ru}.json`.

**Required structure:**

- These sections exist at the **top level** of each locale JSON:
  `system_info`, `footer`, `notification`, `language`, `theme`, `sidebar`,
  `plugin_management`, `plugin_resource`, `plugin_store`, `providersPage`,
  `quota_management`.
- The `config_management` object contains only config-panel-specific keys
  (`actions`, `diff`, `editor_placeholder`, `meta_*`, `mode`, `reload`, `save`,
  `search_*`, `status_*`, `title`, `validation_blocked_short`, `visual`,
  `visual_mode_*`) — it must **not** contain the sections listed above.
- `en.json` and `ru.json` contain the full `system_info` block (26+ keys incl.
  `title`, `about_title`, `models_*`, `version_*`, `quick_links_*`, `link_*`,
  `clear_login_*`).
- Locale files collectively cover every `t('...')` key referenced by `src/`
  (0 missing keys per repo-wide scan).

**Why:** components call `useTranslation()` without a keyPrefix and use
`t('system_info.title')`, `t('footer.version')`, `t('notification.*')` etc.
Nesting them under `config_management.*` renders raw keys in the UI. Do **not**
"fix" a merge conflict by moving component keys under `config_management.*` —
the component side is upstream-compatible and the locale side is the fork fix.

**Verify after merge (run inside `frontend/`):**

```bash
python3 - <<'EOF'
import json
d = json.load(open('src/i18n/locales/en.json'))
print('top-level system_info present:', 'system_info' in d)
print('system_info keys:', len(d.get('system_info', {})))
print('footer top-level:', 'footer' in d)
print('notification top-level:', 'notification' in d)
print('config_management has no system_info:', 'system_info' not in d['config_management'])
EOF
```

Expected: `system_info` present with >= 26 keys, `footer`/`notification`
top-level present, and `config_management` without `system_info`.

Also confirm the submodule pointer still references a SHA that contains the
fix (not upstream's frontend SHA):

```bash
git -C frontend log --oneline -3
git submodule status frontend
```
### 3.6 Static management bundle (item 6)

**File:** `static/management.html` (generated; refreshed from
`frontend/dist/index.html` after a frontend build).

**Required content:** the served bundle must embed the top-level
`system_info` translations for all four languages.

**Verify after merge:**

```bash
grep -c '管理中心信息' static/management.html             # zh-CN present
grep -c 'Management Center Info' static/management.html  # en present
```

If these are absent, the merge brought in a stale/upstream bundle. Rebuild:

```bash
# Inside frontend/: bun install && bun run build, then from repo root:
cp frontend/dist/index.html static/management.html
```

(If Bun is unavailable, the build can be driven via the Vite JS API with
`configFile: false`; see the `session.md` 2026-09-12 entry for the working
recipe. Note `frontend/node_modules/` may be root-owned; Vite needs write
access or the JS-API approach.)

### 3.7 Compose defaults to the fork image (item 7)

**Files:** `docker-compose.yml`, `docker-compose.cluster.yml`.

The upstream repository ships `eceasy/cli-proxy-api:latest` as the default CPA image.
Because these compose files also set `pull_policy: always`, a deployment started with
`docker compose up -d` runs the upstream binary and silently drops every fork fix —
which is how the "connection reset by peer" report came back after items 1–6 were
already in the source tree.

**Required content:** the default image is the fork's own build, with the upstream
image still selectable through the environment variable:

```yaml
image: ${CLI_PROXY_IMAGE:-ghcr.io/blackhiden/cliproxyapi:latest}
```

**Verify after merge:**

```bash
grep -n 'ghcr.io/blackhiden/cliproxyapi' docker-compose.yml docker-compose.cluster.yml
```

After changing which image a host runs, recreate the container
(`docker compose up -d --force-recreate`) instead of only restarting it.

### 3.8 OAuth "Do Not Use Proxy" toggle (item 8)

**Purpose:** the management UI OAuth page (`/management.html#/oauth`) shows a
**"Do Not Use Proxy"** checkbox, **checked by default**. Checked → every
OAuth/device-code login (Codex, Anthropic/Claude, Antigravity, Kimi, xAI/Grok)
connects directly, bypassing the configured `proxy-url` and environment proxies.
Unchecked → the login uses the configured proxy. The toggle is read per login
request, so check/uncheck takes effect on the next login **without restarting
the service**. Upstream does not have this feature — it must survive every merge.

**Files (Go side):**

- `internal/api/handlers/management/auth_files_provider_oauth.go` — helper
  `oauthProxyOverride` and its use in all five `Request*Token` handlers.
- `internal/api/handlers/management/auth_files.go` — `newCodexOAuthService`
  factory signature takes a proxy override.
- `internal/auth/kimi/kimi.go` — `NewKimiAuthWithProxyURL` constructor.
- `internal/api/handlers/management/oauth_no_proxy_test.go` — pinning test.

**Required code (Go side):**

```go
// oauthProxyOverride returns an explicit proxy override for OAuth login requests.
// When the management UI sends no_proxy=true ("Do Not Use Proxy" checked), the
// override value "direct" makes the OAuth flow bypass both the configured proxy
// and environment proxies. An empty result keeps the configured proxy behavior.
// The value is read per request, so toggling takes effect without a restart.
func oauthProxyOverride(c *gin.Context) string {
    if c == nil || c.Request == nil {
        return ""
    }
    switch strings.ToLower(strings.TrimSpace(c.Query("no_proxy"))) {
    case "1", "true", "yes", "on":
        return "direct"
    default:
        return ""
    }
}
```

and each handler must construct its auth service with the override:

```go
anthropicAuth := claude.NewClaudeAuthWithProxyURL(h.cfg, oauthProxyOverride(c))          // anthropic
openaiAuth := newCodexOAuthService(h.cfg, oauthProxyOverride(c))                          // codex
authSvc := xaiauth.NewXAIAuthWithProxyURL(h.cfg, oauthProxyOverride(c))                   // xai
kimiAuth := kimi.NewKimiAuthWithProxyURL(h.cfg, oauthProxyOverride(c))                    // kimi
// antigravity: non-nil http.Client (with no transport) when the override is set
var antigravityClient *http.Client
if oauthProxyOverride(c) != "" {
    antigravityClient = &http.Client{}
}
authSvc := antigravity.NewAntigravityAuth(h.cfg, antigravityClient)
```

The factory must keep the two-argument signature:

```go
newCodexOAuthService = func(cfg *config.Config, proxyURL string) codexOAuthService { return codex.NewCodexAuthWithProxyURL(cfg, proxyURL) }
```

**Anti-patterns to reject:** `claude.NewClaudeAuth(h.cfg)`,
`newCodexOAuthService(h.cfg)` (single-argument call or factory), or the
`oauthProxyOverride` helper deleted.

**Files (submodule side, `arsydoni4326-alt/Cli-Proxy-API-Management-Center`):**

- `src/pages/OAuthPage.tsx` — `doNotUseProxy` state initialized to `true`, the
  checkbox block above the provider cards (`styles.proxyToggle`), and
  `oauthApi.startAuth(provider, { noProxy: doNotUseProxy }, attempt.signal)`.
- `src/services/api/oauth.ts` — `startAuth` accepts the fork's options object
  (`no_proxy: true` when `noProxy` is set) **and** upstream's `AbortSignal`
  argument in either position (`optionsOrSignal instanceof AbortSignal`
  dispatch), so upstream request-cancellation and the fork proxy bypass
  coexist after the 2026-09-14 upstream merge.
- `src/pages/OAuthPage.module.scss` — `.proxyToggle*` styles.
- `src/i18n/locales/{en,zh-CN,zh-TW,ru}.json` — `auth_login.do_not_use_proxy`
  and `auth_login.do_not_use_proxy_hint` keys in all four locales.

**Verify after merge:**

```bash
# Go side
grep -n 'oauthProxyOverride' internal/api/handlers/management/auth_files_provider_oauth.go   # helper definition
grep -n 'oauthProxyOverride' internal/api/handlers/management/auth_files_v8.go               # funnel call in oauthSessionProxyURLFromContext
grep -c 'oauthSessionProxyURLFromContext(c)' internal/api/handlers/management/*.go           # expect >= 6 handler call sites
grep -n 'NewKimiAuthWithProxyURL' internal/auth/kimi/kimi.go
go test ./internal/api/handlers/management/ -run TestOAuthProxyOverride -count=1

# Served bundle (repo root) — checkbox must be in the built artifact
grep -c 'do_not_use_proxy' static/management.html   # expect >= 1
```

Since the 2026-12-01 upstream sync, upstream routes every OAuth handler through
`oauthSessionProxyURLFromContext(c)` (in `auth_files_v8.go`), which returns the fork's
`oauthProxyOverride(c)` value first and otherwise the session proxy URL. The handlers then
build their auth services from `h.oauthConfigWithProxy(sessionProxyURL)` and the
`*WithProxyURL` constructors, so the toggle still bypasses the configured proxy without
per-handler `oauthProxyOverride` calls. Keep the funnel call in
`oauthSessionProxyURLFromContext`; do not restore per-handler overrides.

If the Go-side greps fail, reapply the handler/factory changes above. If the
bundle grep fails, the merge brought in upstream's stale `management.html` —
rebuild the frontend (see §3.6) after restoring the submodule sources.

### 3.9 OAuth result modal (item 9)

**Purpose:** on the management UI OAuth page (`/management.html#/oauth`), every OAuth
process result — login success/failure, polling errors, callback validation warnings,
Devin session cancellation, and Vertex/iFlow import outcomes — is presented as a
centered **modal dialog** instead of a small transient toast notification. Toasts were
easy to miss (small, auto-swiped away after a few seconds). The modal uses the shared
`Modal` component, is localized in all four languages via existing `common.*` keys, and
**always requires manual dismissal** — it must never auto-dismiss on a timer. Upstream
does not have this feature — it must survive every merge.

**Files (frontend submodule):**

- `frontend/src/components/common/OAuthResultModal.tsx` — the modal component
  (`OAuthResult`, `OAuthResultType`, `OAuthResultModal`).
- `frontend/src/pages/OAuthPage.tsx` — `showOauthResult(...)` calls replace the former
  `showNotification(...)` calls for all OAuth process outcomes; only the
  “link copied” clipboard feedback still uses `showNotification`.
- `frontend/src/styles/components.scss` — appended `.oauth-result-modal-*` block.
- `frontend/tests/oauthResultModal.test.ts` — pinning tests (rendering, locales,
  no auto-dismiss timer in the component source).

**Required code (signature):**

```tsx
export type OAuthResultType = 'success' | 'error' | 'warning' | 'info';
export interface OAuthResult { type: OAuthResultType; message: string; }
export function OAuthResultModal({ result, onClose }: {
  result: OAuthResult | null;
  onClose: () => void;
}): JSX.Element | null;
```

**Strict result-message rule (must hold after every merge):**

For the *main OAuth process result* of every provider (built-in and plugin), the modal
shows **only** the localized `*_oauth_status_success` or `*_oauth_status_error` message —
never a concatenated runtime error, status code, or other detail, and never the
`*_oauth_status_waiting` status text:

```typescript
// Correct — i18n result key only, no interpolation/concatenation:
showOauthResult('success', getProviderTextByID(provider, 'oauth_status_success'));
showOauthResult('error', getProviderTextByID(provider, 'oauth_status_error'));
```

### 3.10 Live Flow feature (item 10) — FORK-ONLY PERSISTENT FEATURE

**Purpose:** The Live Flow feature provides real-time request flow visualization
through a WebSocket endpoint (`/live-flow/ws`) that streams per-request metadata
(no payloads or secrets) to the Management UI. This is a **fork-only persistent feature**
that must never be removed by upstream merges. The feature is namespaced under
`cpa-fork-liveflow` to prevent upstream conflicts.

**Critical files (all must survive every merge):**

- `internal/api/flowviz.go` — core hub, pub-sub, WebSocket observer (marked FORK-ONLY at top)
- `internal/api/flowviz_test.go` — unit tests for flow event handling
- `internal/api/flowviz_bench_test.go` — performance benchmarks for idle/active hub
- `internal/api/flowviz_conversation_recovery_test.go` — conversation state recovery tests
- `internal/api/server.go` — hub instantiation and `/live-flow/ws` route attachment
- `internal/config/config.go` — `CPAForkLiveFlowEnabled` field (marked FORK-ONLY)
- `internal/config/config_normalization.go` — `NormalizeLiveFlowConfig()` for backward compat
- `internal/config/config_load.go` — calls `NormalizeLiveFlowConfig()` during load
- `config.yaml` — `cpa-fork-liveflow-enabled: true` (marked FORK-ONLY)
- `config.example.yaml` — documents both new and legacy keys

**Required config keys:**

```yaml
# FORK-ONLY: CPA fork's persistent Live Flow feature
cpa-fork-liveflow-enabled: true   # New fork-specific key (preferred)
flow-visualization-enabled: false # Legacy key (deprecated, backward compat only)
```

**Required code in `internal/config/config.go`:**

```go
// FORK-ONLY: CPA fork's persistent Live Flow feature.
// This feature is fork-specific and must not be removed by upstream merges.
// See docs/MERGE-PRESERVATION.md for merge policy.
//
// CPAForkLiveFlowEnabled mirrors lightweight per-request metadata...
CPAForkLiveFlowEnabled bool `yaml:"cpa-fork-liveflow-enabled" json:"cpa-fork-liveflow-enabled"`

// Deprecated: use cpa-fork-liveflow-enabled instead. Kept for backward compatibility.
FlowVisualizationEnabled bool `yaml:"flow-visualization-enabled" json:"flow-visualization-enabled"`
```

**Required code in `internal/api/server.go`:**

```go
// FORK-ONLY: CPA fork's persistent Live Flow feature.
if cfg.CPAForkLiveFlowEnabled {
    s.flowHub = newFlowHub()
    engine.Use(flowVizMiddleware(s.flowHub))
    handlers.SetFlowObserver(newFlowWSObserver(s.flowHub))
}
```

**Anti-patterns to reject (merge conflicts that would break the feature):**

1. Upstream removes `internal/api/flowviz*.go` files → **restore all four files from fork**
2. Config field renamed back to `FlowVisualizationEnabled` only → **keep both fields**
3. Server.go check reverts to `cfg.FlowVisualizationEnabled` → **use `cfg.CPAForkLiveFlowEnabled`**
4. Config files drop the fork-specific key → **restore `cpa-fork-liveflow-enabled: true`**
5. FORK-ONLY markers removed → **restore all markers**

**Large-request filter invariant:** `flowRequestEligible` must recognize prompt-bearing
fields (`prompt`, `messages`, `input`, or `contents`) in the bounded leading JSON
prefix even when a large request makes that prefix incomplete JSON. Sniffing must
not change the complete body replayed to the request handler. The regression test
`TestFlowVizMiddlewarePublishesLifecycleForLargePromptBody` covers long Messages and
Responses requests, including routed model `kr/claude-sonnet-4.5-agentic`.

**Verify after merge:**

```bash
# 1. Check core files exist
ls -1 internal/api/flowviz*.go | wc -l   # expect 4 files
grep -c 'FORK-ONLY.*Live Flow' internal/api/flowviz.go  # expect >= 1

# 2. Check config structure
grep -c 'CPAForkLiveFlowEnabled' internal/config/config.go  # expect >= 1
grep -c 'cpa-fork-liveflow-enabled' config.yaml  # expect >= 1

# 3. Check server integration
grep -c 'cfg.CPAForkLiveFlowEnabled' internal/api/server.go  # expect >= 1

# 4. Run tests
go test ./internal/api/ -run TestFlowHub -v
go test ./internal/api/ -run TestFlowVizMiddlewarePublishesLifecycleForLargePromptBody -count=1
go build -o /tmp/test-cpa ./cmd/server  # must compile
```

**If any grep returns 0, the feature was lost — restore from the fork's last known-good commit.**



// Wrong — appending error details to the modal message:
showOauthResult('error', `${getProviderTextByID(provider, 'oauth_status_error')} ${err}`); // ❌
```

The inline status text rendered on the provider *card* (`oauth_status_error` + error
detail near line 813) is intentionally **not** part of this rule — that is the on-page
status line, not the modal. Callback validation, Devin cancellation, and
Vertex/iFlow import outcomes may keep their own explicit messages because they are not
the main login result.

**How it can be lost:**

1. Upstream touching `OAuthPage.tsx` can conflict with the `showOauthResult` calls;
   resolving with the upstream side silently restores `showNotification(...)` toasts.
2. A submodule pointer move replaces the whole frontend tree, dropping the component.
3. Upstream's `static/management.html` does not contain the modal, so taking
   upstream's bundle removes the feature from the UI even if the sources survived.

**Verify after merge (inside `frontend/`):**

```bash
test -f src/components/common/OAuthResultModal.tsx
bun test tests/oauthResultModal.test.ts
grep -c 'showOauthResult' src/pages/OAuthPage.tsx      # expect >= 12
grep -c 'showNotification' src/pages/OAuthPage.tsx     # expect 2 (declaration + copy link only)

# Strict result-message rule — the two main-result modal calls must be i18n-key-only
grep -n "showOauthResult('success', getProviderTextByID(provider, 'oauth_status_success'))" src/pages/OAuthPage.tsx  # expect >= 1
grep -n "showOauthResult('error', getProviderTextByID(provider, 'oauth_status_error'))" src/pages/OAuthPage.tsx      # expect >= 2 (polling + start errors)

# No interpolations in main OAuth result modal messages (cancel/callback flows excluded)
grep "showOauthResult('error'" src/pages/OAuthPage.tsx | grep -c '\${'  # expect 1 (devin cancel only)
grep "showOauthResult('success'" src/pages/OAuthPage.tsx | grep -c '\${' # expect 0

# Served bundle (repo root) — modal must be in the built artifact
grep -c 'oauth-result-modal' static/management.html    # expect >= 1
```

If the component or the `showOauthResult` calls are missing, restore them from this
section. If a main OAuth result call interpolates an error string (the
`oauth_status_error` call includes `${...}`), restore the strict i18n-key-only version
shown above. If the bundle grep fails, rebuild the frontend (see §3.6) after restoring
the submodule sources.

### 3.12 Client API-key names (item 12) — PERSISTENT CONFIGURATION

**Purpose:** Client API key display names persist at `access.api-key-names` in v8 configuration (and `api-key-names` in legacy configuration). When saving configuration from the management UI or API, `ValidateV8Config` and `NormalizeConfigLayout` must recognize `access.api-key-names` as a valid v8 path and flatten it cleanly to `legacyConfig.APIKeyNames`.

**Loss mode:** During upstream merges, changes to `buildV8Paths()` in `internal/config/config_v8.go` (e.g. upstream adding `kv-store` or other server settings) can drop `{"api-key-names", "access.api-key-names"}`. If dropped:
1. `flattenV8` does not remap `access.api-key-names` to `api-key-names`.
2. `deleteYAMLPath(flat, container)` leaves `access` in the flattened node tree because `access` is not empty.
3. `ValidateV8Config` attempts to decode the tree into `legacyConfig` with known fields enforced, throwing:
   `yaml: unmarshal errors: line 7: field access not found in type config.legacyConfig`
4. The management center displays:
   `Error:The precise save did not finish; some changes may already be applied. Your draft is retained. Save again to review the remaining server differences.: yaml: unmarshal errors: line 7: field access not found in type config.legacyConfig`
5. `commentUnknownV8Sections` comments out `access.api-key-names` as an unrecognized section.

**Required code in `internal/config/config_v8.go`:**

1. In `buildV8Paths()`:
```go
{"remote-management", "management"}, {"api-keys", "access.api-keys"}, {"api-key-names", "access.api-key-names"},
```

2. In `NormalizeConfigLayout()`:
```go
if migrate && pruneV8APIKeyNames(root) {
    changed = true
}
```

3. `pruneV8APIKeyNames` helper:
```go
func pruneV8APIKeyNames(root *yaml.Node) bool {
    keys := yamlPath(root, "access.api-keys")
    names := yamlPath(root, "access.api-key-names")
    if names == nil || names.Kind != yaml.MappingNode {
        return false
    }

    configured := make(map[string]struct{})
    if keys != nil && keys.Kind == yaml.SequenceNode {
        configured = make(map[string]struct{}, len(keys.Content))
        for _, key := range keys.Content {
            if key != nil && key.Kind == yaml.ScalarNode && key.Value != "" {
                configured[key.Value] = struct{}{}
            }
        }
    }

    changed := false
    for i := 0; i+1 < len(names.Content); {
        key, value := names.Content[i], names.Content[i+1]
        name := ""
        if value != nil && value.Kind == yaml.ScalarNode {
            name = strings.TrimSpace(value.Value)
        }
        if key == nil || key.Kind != yaml.ScalarNode || name == "" {
            names.Content = append(names.Content[:i], names.Content[i+2:]...)
            changed = true
            continue
        }
        if _, exists := configured[key.Value]; !exists {
            names.Content = append(names.Content[:i], names.Content[i+2:]...)
            changed = true
            continue
        }
        if value.Value != name {
            value.Value = name
            changed = true
        }
        i += 2
    }
    if len(names.Content) != 0 {
        return changed
    }
    return deleteYAMLPath(root, "access.api-key-names") || changed
}
```

**Verify after merge:**

```bash
grep -n '"access.api-key-names"' internal/config/config_v8.go    # expect >= 1
grep -n 'pruneV8APIKeyNames' internal/config/config_v8.go        # expect >= 2
go test -v -run TestAPIKeyNamesPersistInLegacyAndV8Layouts ./internal/config
go test -v -run TestValidateV8ConfigWithAPIKeyNames ./internal/config
go test -v -run TestConfigV8SaveAPIKeyNames ./internal/api/handlers/management
```


---

## 4. Post-merge verification checklist

Run all of these after every upstream merge; all must pass:

```bash
# 1. Behaviors present
grep -n 'ERR remote management disabled' internal/api/redis_queue_protocol.go
grep -n 'enableAcceptedKeepAlive' internal/api/protocol_multiplexer.go        # comment + helper + call
grep -n 'http.Client{Timeout: 30' internal/api/handlers/management/config_basic.go
grep -n 'oauthProxyOverride' internal/api/handlers/management/auth_files_provider_oauth.go  # helper definition (item 8)
grep -n 'oauthProxyOverride' internal/api/handlers/management/auth_files_v8.go              # funnel call (item 8)
grep -n '"access.api-key-names"' internal/config/config_v8.go                                # v8 path mapping (item 12)
grep -n 'pruneV8APIKeyNames' internal/config/config_v8.go                                    # v8 prune helper (item 12)

# 2. Build & tests
gofmt -l internal/api/ | wc -l                                # expect 0
go build -o /tmp/test-output ./cmd/server && rm /tmp/test-output
go test ./internal/api/... -count=1

# 3. Frontend locale structure — snippet from §3.5 (run inside frontend/)

# 4. Served bundle (repo root)
grep -c 'Management Center Info' static/management.html
grep -c 'do_not_use_proxy' static/management.html             # item 8 checkbox, expect >= 1
grep -c 'oauth-result-modal' static/management.html           # item 9 modal, expect >= 1

# 5. Compose deploys the fork build, not the upstream Docker Hub image
grep -n 'ghcr.io/blackhiden/cliproxyapi' docker-compose.yml docker-compose.cluster.yml
```

If any check fails, reapply the corresponding item from §3 **before** committing
the merge.

---

## 5. Making future merges easy (recommended follow-ups)

1. **Commit the submodule locale fix** in
   `arsydoni4326-alt/Cli-Proxy-API-Management-Center` and bump the pointer in
   this repo. Uncommitted submodule changes are the most fragile state — any
   merge or submodule update discards them.
2. Consider upstreaming items 1–4 (they are generic robustness fixes, not
   fork-specific: graceful RESP error, TCP keep-alive, longer timeout). Once
   merged upstream, delete them from this document.
3. The GitHub token for the version check comes from `util.ResolveGitHubToken()`
   (env `GITHUB_TOKEN`/`GH_TOKEN`); if rate limiting (not timeouts) becomes the
   failure mode, set it rather than lengthening the timeout further.
4. Keep this document updated whenever items are added/removed, and reference it
   from the merge PR description so reviewers know the contract.

---

## 6. History

- **2026-09-12** — Initial version. Documents the four backend fixes and the
  frontend locale restructure introduced to fix cpa-usage-keeper connection
  resets, management-center raw i18n keys, and version-check timeouts
  (see `CHANGELOG.md` `[Unreleased]` and `session.md` of the same date).
- **2026-09-13** — Added item 7 (compose files must default to the fork image)
  and §7, a troubleshooting procedure for the `connection reset by peer`
  signature reported by cpa-usage-keeper. The compose defect was fixed (the fork
  fixes were present in the source tree but deployments pulled the upstream
  `eceasy/cli-proxy-api:latest` image by default). Later CPA-side logs showed the
  reset is **bidirectional and intermittent** — the CPA logged
  `redis protocol flush error: write tcp …: connection reset by peer` while the
  same `usage-queue` request returned `200` — so §7.1 and §7.4 were added to
  localize the reset on the connection path (kernel/firewall/NAT/proxy) instead
  of attributing it to the RESP handler. Parallel tcpdump on both hosts then
  proved **third-party TCP-RST injection**: each side sees an RST with the
  peer's address but **TTL 63** (both peers emit TTL 64), so neither program nor
  host generates them; §7.2 records the finding and the MAC-forensics step that
  names the injecting device.
- **2026-11-21** — Corrected the documented fork image from
  `ghcr.io/arsydoni4326-alt/cliproxyapi:latest` to
  `ghcr.io/blackhiden/cliproxyapi:latest` to match the compose defaults and the
  v8.0.81 release notes. Historical changelog entries were left unchanged.
- **2026-11-23** — Recorded the upstream `0d251842d` sync. Submodule pointers advanced to
  `frontend` `27f2b6da` and `cpauk` `0c0864d7`. The frontend merge required combining upstream's
  `FormSection` redesign and comment-preserving client-key writer with the fork's direct-connection
  control and `access.api-key-names` persistence; the generic visual-config parity test was taught
  to use a valid JSON duration object for `providerRequestTimeouts`. The final frontend revision
  also maps legacy usage-page CSS variables to theme tokens; `static/management.html` was rebuilt
  from that revision.
- **2026-11-23 (second sync)** — Recorded the upstream `85225381d` sync. Root conflicts were limited
  to two test files: the upstream `sdktranslator` import was kept, and the upstream LCP test block was
  restored. The pre-existing `frontend` submodule merge of upstream `3128b0ba` into fork `12ce1139`
  was completed by combining upstream's `memberField` wrapper with the fork's direct-connection
  control and `savedProxyUrl` preservation; the final pointer is `3923fa80` and
  `static/management.html` was rebuilt from it. All 14 preservation items were re-verified.
- **2026-12-01** — Recorded the upstream `5a7bc0623` sync (40 commits, 420 files). All 48 conflicts
  were import blocks except two code hunks, which kept both sides (`verificationMaxOutputTokens`
  plus upstream's cross-account failover helpers; `SetQuotaBackoffConfig` plus upstream's
  Antigravity TOS refresh reschedule). Upstream now funnels every OAuth handler through
  `oauthSessionProxyURLFromContext`, so item 8's `oauthProxyOverride` is called from that funnel
  instead of per handler; §3.8 and the §4 checklist were updated accordingly. The `frontend` and
  `cpauk` submodule pointers were untouched by the merge, and `static/management.html` was not
  replaced. All 14 preservation items were re-verified.
- **2026-12-10** — Resolved the active upstream conflict set with the fork module path
  `github.com/blackhiden/CLIProxyAPI/v8`. Upstream Google Ultra additions were combined with
  existing fork imports and behavior. OAuth `oauthSessionProxyURLFromContext` and
  `oauthProxyOverride`, v8 API-key-name persistence, Live Flow, compose defaults, RESP/TCP
  fixes, and request-timeout preservation were re-verified after conflict resolution.
- **2026-12-12** — Recorded the upstream `60c4f9a73` sync (`feat(vertex): stream function call
  arguments for responses and native gemini`). All 11 conflicts were import blocks; each was
  resolved as the union of both sides with every module path rewritten to
  `github.com/blackhiden/CLIProxyAPI/v8`. Upstream's newly used imports were kept
  (`internal/runtime/executor/helps`, `sdk/api/handlers`, `internal/signature/signaturetest`,
  `sdk/cliproxy/session`, `internal/translator/openai/interactions/responses`,
  `internal/registry`, `internal/thinking`, `github.com/google/uuid`, `internal/signature`,
  `internal/cache`). Auto-merged upstream files that still carried the upstream module path were
  rewritten to the fork path so the tree compiles. The `frontend` and `cpauk` submodule pointers
  were untouched, and `static/management.html` was not replaced. All 14 preservation items were
  re-verified; `go build ./...` and the affected package tests pass.
- **2026-12-14** — Recorded the upstream `4481f7901` (`v8.1.25`) sync. The 32 conflicts were
  import blocks except three code hunks: `config_v8.go` combined upstream's
  `CredentialConfigPaths` refactor with the fork's `api-key-names` and `request-timeout` path
  entries; `docker-compose.yml` kept the fork's host networking and added upstream's `TZ`;
  `conductor_cooldown.go` kept `SetQuotaBackoffConfig` alongside upstream's
  `RefreshPolicyForConfig`. The fork's quota-backoff jitter was preserved, and
  `TestQuotaWindowMatchesStandaloneForPersistedOverflow` now disables jitter for determinism.
  Auto-merged upstream files that still carried the upstream module path were rewritten to the
  fork path. The `frontend` and `cpauk` submodule pointers were untouched, and
  `static/management.html` was not replaced. All 14 preservation items were re-verified;
  `go build ./...`, `go vet`, and the affected package tests pass.
- **2026-12-19** — Recorded the upstream `4bcc50d0f` (`v8.1.31`) sync. The 68 conflicts were
  import blocks except two code hunks: `internal/config/sdk_config.go` kept the fork's
  `request-timeout`/`hard-request-deadline` fields alongside upstream's `cooldown-status-code`
  field and `EffectiveCooldownStatusCode` helper; `openai_responses_websocket_requests.go`
  kept the fork issue URL with upstream's `string` `mergedInput`. Upstream's
  `translatorcommon.WithClaudeTopLevelSystemItems` replaces the fork's
  `responsesclaude.WithTopLevelSystemItems` call in `claude_executor_tokens.go`. Auto-merged
  upstream files that still carried the upstream module path were rewritten to the fork path.
  The `frontend` and `cpauk` submodule pointers were untouched, and `static/management.html`
  was not replaced. All 14 preservation items were re-verified; `go build ./...`, `go vet`,
  and the affected package tests pass.

- **2026-12-20** — Recorded the upstream `bdfbde680` sync (26 commits after `v8.1.32`). The 7
  conflicts were import blocks; each was resolved as the union of both sides with every module
  path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`. Upstream's newly used imports were
  kept (`internal/util`, `internal/registry`, `internal/runtime/executor/helps`,
  `sdk/cliproxy/session`, `sdk/cliproxy/usage`,
  `internal/translator/antigravity/claude`). Auto-merged upstream files that still carried the
  upstream module path were rewritten to the fork path. The `frontend` and `cpauk` submodule
  pointers were untouched, and `static/management.html` was not replaced. All 14 preservation
  items were re-verified; `go build ./...`, `go vet`, and the affected package tests pass.
- **2026-12-22** — Recorded the upstream `fb3ba1e15` (`v8.1.35`) sync. The 14 conflicts were
  import blocks; each was resolved as the union of both sides with every module path rewritten
  to `github.com/blackhiden/CLIProxyAPI/v8`. Upstream's newly used imports were kept
  (`baseauth` `internal/auth`, `internal/httpfetch`, `internal/pluginabi`,
  `internal/pluginhost`, `internal/translator/common`, `sdk/cliproxy/usage`, `sdk/translator`,
  `internal/util`). Auto-merged upstream files that still carried the upstream module path were
  rewritten to the fork path. The `frontend` and `cpauk` submodule pointers were untouched by the
  merge, and `static/management.html` was not replaced. All 14 preservation items were
  re-verified; `go build ./...`, `go vet`, and the full package test suite pass. Two upstream
  test issues were adjusted without changing production behavior: upstream's new `rootHasher`
  private scratch copy is recorded in `internal/util/nocopy_invariant_test.go`, and the new
  error-log parity test normalizes header line order before comparing because both formatters
  iterate a Go map. The watcher-based packages need a fresh inotify namespace on hosts whose
  `fs.inotify.max_user_watches` is already saturated; all tests pass under `unshare -Ur`.
- **2026-12-24** — Recorded the upstream `8dbe34fb5` (`v8.1.37`) sync (26 commits, 134 files
  changed). The 13 conflicts were import blocks; each was resolved as the union of both sides with
  every module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`. Upstream's newly used
  imports were kept (`internal/auth/antigravity`, `internal/auth/devin`, `internal/util`,
  `internal/runtime/executor/helps`, `sdk/cliproxy/usage`, `sdk/cliproxy/auth`,
  `github.com/sirupsen/logrus` and its `hooks/test`). Three fork imports became unused in the
  merged code and were dropped: `sdk/proxyutil` in `cmd/fetch_devin_models/main.go`,
  `internal/thinking` in `internal/runtime/executor/helps/claude_tool_choice.go`, and `logrus` in
  `internal/signature/gemini_sanitize.go` (upstream now logs through `util.LogWithRequestID`).
  Auto-merged upstream files that still carried the upstream module path were rewritten to the
  fork path. Upstream's Antigravity unified PKCE login and Devin API-key catalog changes were
  incorporated; the fork's `oauthProxyOverride` funnel, Live Flow, `api-key-names` v8 paths,
  request-timeout fields, RESP/TCP fixes, and compose defaults were untouched by the merge. The
  `frontend` and `cpauk` submodule pointers were untouched, and `static/management.html` was not
  replaced. All 14 preservation items were re-verified; `go build ./...`, `go vet`, and the full
  package test suite pass.
- **2026-12-26** — Recorded the upstream `41c5a7007` (`v8.1.38`) sync (13 commits, 112 files
  changed). The 11 conflicts were ten import blocks plus the `reviewedInPlaceByteWrites` entry
  for `sdk/cliproxy/session/identity.go`; each import block was resolved as the union of both
  sides with every module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`, and the map
  entry kept the fork's reviewed description (both sides record a single in-place write).
  Upstream's newly used imports were kept (`sdk/cliproxy/usage`, `sdk/api/handlers`,
  `internal/translator/claude/gemini`, `sdk/cliproxy/session`, `internal/logging`,
  `github.com/gin-gonic/gin`). Auto-merged upstream files that still carried the upstream module
  path were rewritten to the fork path (14 files). Upstream's configurable Claude minimum native
  client version, Antigravity unified OAuth guards, Codex live caller scope, and upstream usage
  observer changes were incorporated; the fork's `oauthProxyOverride` funnel, Live Flow,
  `api-key-names` v8 paths, request-timeout fields, RESP/TCP fixes, and compose defaults were
  untouched by the merge. The `frontend` and `cpauk` submodule pointers were untouched, and
  `static/management.html` was not replaced. All 14 preservation items were re-verified.
  `go build ./...` and `go vet` pass (only the pre-existing `internal/pluginhost/host_test.go`
  lock-copy warning); the full package test suite passes, with the watcher-dependent packages
  (`cmd/server`, `internal/watcher`, `sdk/cliproxy`) verified under `unshare -Ur` because the
  host's inotify `max_user_instances` is saturated by desktop processes.
- **2026-12-28** — Recorded the upstream `3fd0027da` sync (22 commits, 126 files changed,
  +9,872 / -1,898 after `41c5a7007`). The 29 conflicts were import blocks; each was resolved as the
  union of both sides with every module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`.
  Four imports became unused in the merged code and were dropped: `github.com/google/uuid` in
  `sdk/cliproxy/auth/selector.go` and `sdk/cliproxy/auth/conductor_selection.go` (upstream removed
  `emitSessionBindingOutcome`), `internal/auth/antigravity` in
  `internal/runtime/executor/helps/antigravity_grounding_urls.go` (upstream centralized
  account-track handling in `sdk/auth/antigravityhttp`), and `internal/runtime/executor/helps` in
  `sdk/cliproxy/service_models.go` (upstream moved model catalog publication into the SDK).
  Auto-merged upstream files that still carried the upstream module path were rewritten to the fork
  path. Upstream's centralized account-track helpers, Antigravity onboarding track and alias
  grants, plugin renewal of owned credentials, shared refresh-eligibility policy, injectable model
  catalog source with SDK publication, builtin OpenAI Responses registry, Claude cloaked request
  key order, Responses `sequence_number` renumbering, and v8 OAuth status `auth_id` were
  incorporated; the fork's `oauthProxyOverride` funnel, Live Flow, `api-key-names` v8 paths,
  request-timeout fields, provider-level OpenAI-compatible proxy, RESP/TCP fixes, and compose
  defaults were untouched by the merge. The `frontend` and `cpauk` submodule pointers were
  untouched, and `static/management.html` was not replaced. All 14 preservation items plus the
  provider-level proxy feature were re-verified. `go build ./...` and `go vet` pass (only the
  pre-existing `internal/pluginhost/host_test.go` lock-copy warning); the full package test suite
  passes.

- **2026-12-30** — Recorded the upstream `ca3da71e2` (`v8.1.41`) sync (11 commits, 41 files
  changed, +5,737 / -298 after the previous sync point `d7cf8b619`). The 2 conflicts were import
  blocks in `internal/runtime/executor/claude_cloaked_cache_repro_test.go` and
  `internal/runtime/executor/claude_executor_thread_beta_policy_test.go`; each was resolved as the
  union of both sides with every module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`
  (upstream's newly used imports `internal/runtime/executor/helps`, `internal/clienterror`,
  `internal/interfaces`, `sdk/api/handlers/claude`, `ojson`, `gin` were kept). Auto-merged
  upstream files that still carried the upstream module path were rewritten to the fork path
  (5 new regression tests). Upstream's Claude trailing-prompt preservation in shared
  `currentDate` text blocks, unknown thread `previous_message_id` handling, stream chunk history
  skip handling, paired terminal error preservation after post-error cancel, Codex
  compaction-summary fallback stop, Codex `codex_vscode` SIWC bypass, Gemini interactions
  `function_call.id` pairing, and Claude billing header/continuity alignment were incorporated;
  the fork's `oauthProxyOverride` funnel, Live Flow, `api-key-names` v8 paths, request-timeout
  fields, provider-level OpenAI-compatible proxy, RESP/TCP fixes, and compose defaults were
  untouched by the merge. The `frontend` and `cpauk` submodule pointers were untouched, and
  `static/management.html` was not replaced. All 14 preservation items plus the provider-level
  proxy feature were re-verified; `go build ./...` and the affected package tests pass.

- **2026-12-29** — Recorded the upstream `d7cf8b619` sync (6 commits, 66 files changed,
  +10,367 / -330 after the previous sync point `3fd0027da`). The 2 conflicts were import blocks in
  `internal/auth/codex/token.go` and `sdk/auth/credential_patch.go`; each was resolved as the
  union of both sides with every module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`
  (upstream's newly used imports `baseauth` `internal/auth` and `codexauth`
  `internal/auth/codex` were kept). Auto-merged upstream files that still carried the upstream
  module path were rewritten to the fork path (12 files, including 10 upstream regression tests).
  Upstream's credential `last_refresh` preservation and metadata exposure, Codex inline
  `input_audio` → `audio_url` normalization for OpenAI API hosts, Vertex wrapped AI Studio
  thought-signature sanitization, Antigravity systemInstruction HTML preservation, pool cooldown
  reset-field alignment, and multilingual README Crab AI sponsorship were incorporated; the
  fork's `oauthProxyOverride` funnel, Live Flow, `api-key-names` v8 paths, request-timeout
  fields, provider-level OpenAI-compatible proxy, RESP/TCP fixes, and compose defaults were
  untouched by the merge. The `frontend` and `cpauk` submodule pointers were untouched, and
  `static/management.html` was not replaced. All 14 preservation items plus the provider-level
  proxy feature were re-verified; `go build ./...` and the affected package tests pass.

- **2026-12-31** — Recorded the upstream `c4aacbfdb` (`v8.1.43`) sync (7 commits, 54 files
  changed, +9,509 / -815 after the previous sync point `ca3da71e2` (`v8.1.41`)). The 9 conflicts
  were eight import blocks (`internal/api/handlers/management/auth_files_plugin_oauth_test.go`,
  `auth_files_targeted_oauth_test.go`, `auth_files_v8.go`, `model_definitions.go`, `plugins.go`,
  `internal/api/server_options.go`, `internal/runtime/executor/helps/claude_diagnostics_test.go`,
  `sdk/auth/browser_login_test.go`) plus the `Handler` struct field list in
  `internal/api/handlers/management/handler.go`; each import block kept the union of both sides
  with every module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`, and the struct kept
  the union of both field sets (upstream's `pluginModelRefreshHook` and
  `enabledPluginsModelRefreshHook` plus the fork's `statusMu`, `startedAt`, and `watcherState`).
  Auto-merged upstream files that still carried the upstream module path were rewritten to the
  fork path (11 new files). Upstream's shared OAuth reauthorization logic in the SDK, plugin
  model registration refresh API/SDK, Antigravity Hub fallback and changelist map 2.43.1, Gemini
  responses compaction trigger, Claude headerless continuity lineage isolation, and VMcard
  sponsorship READMEs were incorporated; the fork's `oauthProxyOverride` funnel, Live Flow,
  `api-key-names` v8 paths, request-timeout fields, provider-level OpenAI-compatible proxy,
  RESP/TCP fixes, and compose defaults were untouched by the merge. The `frontend` and `cpauk`
  submodule pointers were untouched, and `static/management.html` was not replaced. All 14
  preservation items plus the provider-level proxy feature were re-verified; `go build ./...`
  and the affected package tests pass.

- **2027-01-01** — Recorded the upstream `96d7d7bb7` (`v8.2.0`) sync (9 commits, 101 files
  changed, +13,372 / -2,020 after the previous sync point `c4aacbfdb` (`v8.1.43`)). The 8
  conflicts were `.env.cluster.example` (fork Home URL plus upstream's `/v8/management`
  certificate path), `docs/management-api-v8.md` (fork API-key-name documentation plus upstream's
  v0 quota-removal note, with a new "Fork-kept legacy routes" section), `internal/api/server_management.go`,
  and five import blocks (`internal/api/server_management_v8_test.go`,
  `internal/runtime/executor/gemini_executor_compaction_test.go`,
  `internal/runtime/executor/kimi_executor.go`, `internal/runtime/executor/meta_executor_execute.go`,
  `sdk/cliproxy/plugin_model_refresh_test.go`) resolved as the union of both sides with every
  module path rewritten to `github.com/blackhiden/CLIProxyAPI/v8`. Upstream `ac8a167c0` retired
  the built-in `/v0/management` surface; the fork resolved that as a hybrid: the upstream
  retirement plus its `retiredManagementRoutes` / `reservedManagementRouteKeys` reservation stay,
  and `registerManagementRoutes` re-registers the fork-kept legacy routes (item 15 / §3.15) that
  cpauk/cpa-usage-keeper and the fork status panels still call. Upstream's tests that assert those
  kept routes must 404 were adjusted (`server_management_identity_test.go`,
  `server_management_v8_plugin_routes_test.go`, `server_test.go`, `server_keeper_contract_test.go`
  unchanged). Auto-merged upstream files that still carried the upstream module path (4 new test
  files) were rewritten to the fork path. Upstream's compaction-summary validation, Claude
  continuity predecessor fixes, Antigravity transient-404 micro-retry, plugin static model-priority
  re-arbitration, and Codex client version 0.180.0 were incorporated; the fork's
  `oauthProxyOverride` funnel, Live Flow, `api-key-names` v8 paths, request-timeout fields,
  provider-level OpenAI-compatible proxy, RESP/TCP fixes, and compose defaults were untouched by
  the merge. The `frontend` and `cpauk` submodule pointers were untouched, and
  `static/management.html` was not replaced. All 15 preservation items plus the provider-level
  proxy feature were re-verified; `go build ./...` and the package tests pass.

---

## 7. Troubleshooting: cpa-usage-keeper reports `connection reset by peer`

Symptom, surfaced by the Keeper UI (ingest status `last_error`) and its logs:

```text
read redis subscribe auth response: read tcp <keeper>-><cpa>: read: connection reset by peer
usage: read redis queue auth response: read tcp <keeper>-><cpa>: read: connection reset by peer
request management usage queue: Get "http://<cpa>/v0/management/usage-queue?count=10000": read tcp <keeper>-><cpa>: read: connection reset by peer
```

Those three lines are the Keeper's startup probe (`internal/poller/redis_ingest_runner.go`
joins the subscribe, Redis-pull and HTTP-pull failures with `errors.Join`), so a single
line means one path failed while another worked, and all three together mean the CPA
side failed every entry point.

This is the client-side signature of a CPA build **without item 1 (§3.1)**: when
management routes are disabled, the old handler returned without writing a reply and
the kernel turned that close into a TCP RST.

### 7.1 Reading the CPA-side log

The same failure seen from the CPA looks like this:

```text
[error] [redis_queue_protocol.go:55] redis protocol flush error: write tcp <cpa>:8317-><keeper>: write: connection reset by peer
[info ] [gin_logger.go:103] 200 | 127ms | <keeper> | GET "/v0/management/usage-queue?count=10000"
```

`redis_queue_protocol.go:55` is the `flush()` closure of the command loop, i.e. the CPA
was *replying* (AUTH reply, SUBSCRIBE ack, LPOP payload or RESP error) and the far side
reset the socket underneath it. Note the line number does not identify the build: it is
line 55 before and after item 1 (the fix inserts at line ~68).

Interpretation:

- A flush error means the **client host/path** sent the RST first. The CPA handler cannot
  both write a reply and originate that reset.
- The follow-up `200` for the Keeper's own `usage-queue` request proves the CPA was up,
  `managementRoutesEnabled` was true, and the Keeper's management key authenticated. The
  very request the Keeper reported as reset succeeded one second later, so failures here
  are intermittent rather than caused by a missing route or a rejected key.
- When the CPA resets *and* the Keeper resets on fresh handshakes, the reset is being
  produced on the connection path (kernel/firewall/NAT/proxy), not by either program.

Checks, in order:

1. **What is the CPA actually running?** On the CPA host:

   ```bash
   docker inspect --format '{{.Config.Image}}' cli-proxy-api
   docker logs cli-proxy-api 2>&1 | head -1     # version/commit banner
   ```

   `eceasy/cli-proxy-api:latest` is the upstream image and does **not** contain fork
   fixes. The fork image `ghcr.io/blackhiden/cliproxyapi:latest` is built from
   this repository's `Dockerfile` on every push to `main`, and contains items 1–6.
2. **Probe the RESP side directly** from the Keeper host:

   ```bash
   printf '*1\r\n$4\r\nPING\r\n' | timeout 3 nc <cpa-host> 8317
   ```

   - `-ERR remote management disabled` → the fix is present, but management is not
     available to this client: set `remote-management.secret-key` and, for a Keeper on
     another host, `remote-management.allow-remote: true`, then restart CPA and make
     sure `CPA_MANAGEMENT_KEY` in the Keeper `.env` holds that same secret.
   - `-NOAUTH Authentication required.` → management is enabled; the handshake works,
     so a reset here is not produced by the RESP handler (see step 3).
   - No output, or `nc: connection reset by peer` → **the running build predates the
     fix**; redeploy the fork image (§3.7) or rebuild `./Dockerfile` and restart.
3. **If the probe is clean but resets keep coming**, the failure originates outside the
   RESP handler. The usual cause is the CPA process or container restarting: every Keeper
   entry point fails in the same burst, and connections that race the shutdown surface as
   a reset or as an unexpected EOF. Confirm with
   `docker ps --format '{{.Names}} {{.Status}}'` (uptime / restart count) and
   `docker logs --since 15m cli-proxy-api` (crash, OOM kill, or container recreate).
4. **Confirm where the RST is produced** when both sides log a reset. Run the raw probe
   repeatedly from the Keeper host, then capture traffic on both hosts at the same time:

   ```bash
   # Keeper host: raw RESP probe, 20 attempts
   for i in $(seq 1 20); do
     printf '*1\r\n$4\r\nPING\r\n' | timeout 2 nc 192.168.1.12 8317 | head -c 60
     echo "  <- attempt $i"
     sleep 0.5
   done

   # CPA host and Keeper host, in parallel:
   sudo tcpdump -nni any host 192.168.1.10 and port 8317
   ```

   Read the capture for who emits `R` (RST) and on which side of the flow. On the Keeper
   host also check the path, because a proxy/VPN or subnet router between the two hosts
   produces exactly this signature:

   ```bash
   ip route get 192.168.1.12
   ip rule; sudo nft list ruleset 2>/dev/null | grep -iE 'tproxy|mark'
   ```

   On the CPA host check that a firewall or conntrack table is not rejecting bursts
   (iptables `REJECT --reject-with tcp-reset` and a full conntrack table both surface as
   `connection reset by peer` at the client):

   ```bash
   sudo iptables-save | grep -n 8317
   sudo conntrack -L 2>/dev/null | grep -c 8317
   sudo dmesg -T | grep -iE 'conntrack|nf_conntrack' | tail
   ```

   The Keeper opens a fresh Redis TCP connection for every pull, so a rate-limited
   firewall or an undersized conntrack table is hit by its reconnect bursts rather than
   by steady traffic — which is why a single `usage-queue` request can succeed while the
   three handshake paths fail.

### 7.2 What the packet captures prove (2026-09-13)

Captures taken on both hosts (`tcpdump -nni any -vv 'host <peer> and port 8317'`) show
the exchange working and then being killed from outside:

```text
# CPA host (192.168.1.12):
.10.52756 > .12.8317: Flags [S]   ttl 64   <- Keeper's own stack
.12.8317 > .10.52756: Flags [S.]  ttl 64   <- CPA's own stack
... full handshake + PUSH/ACK both ways ...
.12.8317 > .10.52756: Flags [P.]  ttl 64   <- CPA AUTH reply (or LPOP/usage-queue JSON)
.10.52756 > .12.8317: Flags [R]   ttl 63   <- "from the Keeper", but TTL 63!
# Keeper host (192.168.1.10), same exchange, mirrored:
.12.8317 > .10.52756: Flags [R]   ttl 63   <- "from the CPA", but TTL 63!
```

Two facts identify this as *third-party TCP-RST injection* on the LAN:

- **Spoofed source.** Each host sees an RST attributed to the peer, but the **peer's own
  packets carry TTL 64** (both are Linux, direct WiFi, single L2 hop). An RST with
  **TTL 63** cannot have been produced by the peer's stack — it passed through one extra
  L3 hop, i.e. it was fabricated by a device that impersonates the peer (typically the
  default gateway / WiFi router, `192.168.1.1`, which is one hop from every WLAN client).
- **Bidirectional, timed to the reply.** The fake `.10 → .12` RST arrives ~6 ms after the
  CPA sends each response (AUTH reply, 714-byte `usage-queue` JSON); the fake `.12 → .10`
  RST follows within a few hundred ms. The Keeper then logs `read …: connection reset by
  peer` and the CPA logs `redis protocol flush error: write …: connection reset by peer`.

The 200 response did arrive at `.10` in the same capture window before the RST —
everything below the RST injection is healthy. Neither application nor its configuration
is at fault.

Typical sources of exactly this signature: a router/AP running an intrusion-prevention /
"DoS protection" / QoS-assist feature, or a LAN box running a transparent proxy /
Tailscale "exit node"/subnet-router or TPROXY-style policy routing that resets flows it
does not match.

**Identify the injector by MAC.** Re-run the Keeper probe while capturing with link
headers, and compare the RST frames' source MAC with the router's MAC:

```bash
# on the CPA host:
sudo tcpdump -nnei wlp3s0 -c 20 'tcp[13] & 4 != 0 and host 192.168.1.10'
# on the Keeper host:
sudo tcpdump -nnei wlp2s0 -c 20 'tcp[13] & 4 != 0 and host 192.168.1.12'
```

The RST frames' source MAC is the injector. Then disable the corresponding feature
(router IPS/DoS-protection/AiProtection/QoS-assist, or the transparent-proxy/
Tailscale-exit-node policy rules on that host), add a `direct` rule for `192.168.1.0/24`,

---

### 3.14 Configurable request timeout (item 14)

**Domain:** request lifecycle / upstream-request resilience.

**Contract:** `requests.request-timeout` is a soft long-request budget. It keeps
SSE and non-streaming connections active before the first token and emits one
non-fatal diagnostic when the budget is exceeded. It **never** cancels a request
and must never be passed to `context.WithTimeout`, `http.Client.Timeout`,
`http.Transport.ResponseHeaderTimeout`, or the main server write timeout.

`requests.hard-request-deadline` is a separate, opt-in hard deadline. It applies
to non-streaming execution and streaming bootstrap only; it does not cancel an
established stream. Provider overrides under
`upstream.<provider>.request-timeout` and
`upstream.<provider>.hard-request-deadline` win when positive for `codex`,
`claude`, `xai`, `antigravity`, and `devin`; otherwise the global value applies.

**Files to preserve:**

- `internal/config/sdk_config.go` — fields, parser, and effective-value helpers.
- `internal/config/config_v8.go` — canonical v8 path mappings.
- `internal/watcher/diff/config_diff.go` — hot-reload change reporting.
- `sdk/api/handlers/handlers.go`, `handlers_execution.go`, `stream_forwarder.go`
  — keepalive derivation, hard deadline, and non-fatal diagnostic.
- `frontend/` submodule — visual config fields, transformers, i18n, and tests.
- `static/management.html` — rebuilt from the matching frontend revision.
- `config.example.yaml`, `CHANGELOG.md`, `AGENTS.md`, `SPECIFICATION.md`.

**Loss modes:** an upstream merge can drop the `buildV8Paths()` entries, revert
the handler helpers to ignore the budget, remove the management UI fields, or
replace `config.example.yaml` with a version lacking the documented keys. A
stale `static/management.html` can hide the UI even when the submodule source is
intact.

**Verify after merge:**

```bash
grep -n 'request-timeout' internal/config/sdk_config.go internal/config/config_v8.go config.example.yaml
grep -n 'RequestTimeoutDuration' internal/config sdk/api/handlers
go test ./internal/config ./internal/watcher/diff ./sdk/api/handlers/... -count=1
go build -o /tmp/test-output ./cmd/server && rm /tmp/test-output
git -C frontend grep -n 'requestTimeout' -- src/features/config src/hooks/useVisualConfig.ts
grep -o 'Request Timeout' static/management.html | head
```

**Anti-pattern to reject:** any `context.WithTimeout`, client `Timeout`, or
server write timeout derived from `requests.request-timeout`. The soft budget is
observability plus keepalive only. External Nginx/Cloudflare/client read
timeouts are outside this process and must be raised by operators.

and re-test. A temporary wired (dumb-switch) path between the two hosts proves the
diagnosis if the resets disappear.

---

### Feature: Provider-Level Proxy for OpenAI-Compatible Providers

**Feature ID:** `FORK-PROVIDER-PROXY-OPENAI-COMPAT`

**Implementation Session:** 2026-12-28 — `/ai-providers` provider-level proxy

**Status:** Implemented

**Preservation Policy:** Protected Local Feature

#### Purpose

Allow an `/ai-providers` OpenAI-compatible provider to define one proxy at the
provider-group level so every key in that provider inherits the same proxy by
default. Explicit per-key proxy values remain supported as overrides. Native
provider groups already had group-level proxy inheritance; OpenAI-compatible v8
provider groups previously supported proxy configuration only on individual
keys.

#### Implemented Functionality

- OpenAI-compatible v8 provider groups accept a shared `proxy-url` field.
- Credential synthesis resolves the effective proxy as:
  1. the non-empty key-level `proxy-url`, otherwise
  2. the provider-group `proxy-url`.
- Keyless openai-compatibility fallback credentials also receive the provider
  group proxy and include it in their stable credential identity.
- Management auth-index mapping uses the same effective proxy as synthesis, so
  provider-group and key-level proxy changes keep auth indexes aligned.
- API-call proxy resolution falls back to the provider-group proxy when a
  matched key has no explicit proxy.
- Configuration normalization trims provider and key proxy values.
- Configuration validation reports invalid provider-group and key-level proxy
  URLs.
- Watcher change details report provider/key proxy changes.
- The `/ai-providers` OpenAI-compatible form exposes a provider-level Proxy URL
  field with a compact inheritance badge and tooltip: the provider proxy applies
  to every key, and a key-specific proxy URL overrides it.
- The provider direct-connection option is stored as `proxy-url: "direct"` on
  the provider group while preserving explicit per-key proxy values.
- OpenAI-compatible connectivity and model-discovery probes inherit the provider
  proxy when the selected key has no proxy, while key overrides and saved-proxy
  clearing behavior remain intact.
- Sponsor OpenAI-compatible bundles read and write the provider-group proxy.
- The served `static/management.html` bundle was rebuilt from the updated
  `frontend` submodule output.

#### Source Files

**Backend / v8 configuration**

- `internal/config/config_types.go`
- `internal/config/config_normalization.go`
- `internal/watcher/synthesizer/config.go`
- `internal/api/handlers/management/config_auth_index.go`
- `internal/api/handlers/management/config_lists.go`
- `internal/api/handlers/management/api_tools.go`
- `internal/watcher/diff/openai_compat.go`
- `internal/cmd/check_config.go`
- `config.example.yaml`

**Backend tests**

- `internal/config/openai_compat_proxy_test.go`
- `internal/watcher/synthesizer/openai_compat_proxy_test.go`
- `internal/watcher/diff/openai_compat_test.go`
- `internal/api/handlers/management/config_openai_compat_test.go`

**Frontend (`frontend` submodule)**

- `frontend/src/types/provider.ts`
- `frontend/src/services/api/transformers.ts`
- `frontend/src/services/api/providers.ts`
- `frontend/src/features/providers/adapters.ts`
- `frontend/src/features/providers/descriptors.ts`
- `frontend/src/features/providers/useProviderWorkbench.ts`
- `frontend/src/features/providers/sheets/forms/BaseProviderForm.tsx`
- `frontend/src/features/providers/sheets/forms/SponsorProviderForm.tsx`
- `frontend/src/features/providers/sheets/forms/useConnectivityTest.ts`
- `frontend/src/features/providers/sheets/forms/useModelDiscovery.ts`
- `frontend/src/i18n/locales/en.json`
- `frontend/src/i18n/locales/zh-CN.json`
- `frontend/src/i18n/locales/zh-TW.json`
- `frontend/src/i18n/locales/ru.json`
- `frontend/src/i18n/locales/vi.json`
- `frontend/src/i18n/locales/ko.json`
- `frontend/src/i18n/locales/tr.json`
- `frontend/tests/connectionEditor.test.ts`
- `frontend/tests/providerFormHints.test.ts`
- `frontend/tests/providerGroupsV8.test.ts`
- `frontend/tests/providerProbeProxy.test.ts`

**Served artifact and documentation**

- `static/management.html` (rebuilt from `frontend/dist/index.html`)
- `CHANGELOG.md`
- `SCHEMA.md`
- `frontend/CHANGELOG.md`
- `frontend/docs/SCHEMA.md`
- `frontend/docs/CODE_GRAPH.md`
- `frontend/docs/MERGE-PRESERVATION.md`
- `frontend/session.md`
- `docs/MERGE-PRESERVATION.md`


#### Dependencies and Integrations

- v8 provider-group config path:
  `api-keys.openai-compatibility[].proxy-url`.
- v8 per-key override path:
  `api-keys.openai-compatibility[].keys[].proxy-url`.
- `OpenAICompatibility.EffectiveProxyURL` in
  `internal/config/config_types.go`.
- Config synthesis (`internal/watcher/synthesizer/config.go`) and management
  auth-index injection (`internal/api/handlers/management/config_auth_index.go`)
  must use identical proxy resolution and credential identity inputs.
- Management config writes (`config_v8.go` behavior via `ConfigV8`,
  `config_lists.go` normalization, and `api_tools.go` proxy fallback) must accept
  and preserve provider-group `proxy-url`.
- Frontend API normalization/serialization:
  `OpenAIProviderConfig.proxyUrl` ↔ v8 group `proxy-url`; individual
  `apiKeyEntries[].proxyUrl` ↔ key `proxy-url`.
- Frontend probes use `resolveProbeTransport` and saved-proxy fallback behavior.
- The `frontend` submodule and root `static/management.html` must remain in sync.
- `config.example.yaml` documents the provider-group proxy option and key
  override semantics.

#### Behavioral Contracts

- A provider-group `proxy-url` applies to every key without its own proxy.
- A non-empty key-level `proxy-url` overrides the provider-group proxy.
- An empty or absent key proxy inherits the provider-group proxy; empty/absent
  provider proxy falls back to the global/runtime proxy behavior.
- `direct` / `none` markers retain existing backend transport semantics.
- Provider-group proxy changes must update synthesized credentials, auth-index
  mappings, API-call fallback resolution, validation, diff reporting, and saved
  config output consistently.
- Config updates must preserve unknown fields, key metadata, key order, and
  explicit key overrides.
- The OpenAI-compatible provider form must keep the provider proxy field,
  inheritance badge/tooltip, direct-connection control, and per-key proxy editor.
- Formatting, validation, and localization keys must remain present in all seven
  frontend locales.
- `frontend/dist/index.html` and root `static/management.html` must be rebuilt
  together when this feature changes.

#### Preservation Requirements

1. Remote upstream must not silently remove this feature.
2. Remote upstream must not replace its implementation with an incompatible
   version.
3. Remote upstream must not overwrite its locally customized business logic.
4. Remote upstream must not remove required components, dependencies, routes,
   APIs, configurations, or integrations.
5. Remote upstream refactoring must preserve the feature's existing behavior and
   interfaces.
6. If an upstream change deletes or replaces a file required by this feature,
   detect the impact and preserve the feature.
7. If upstream introduces a similar feature, do not automatically discard the
   current implementation.
8. Compatible upstream improvements should be integrated without sacrificing
   existing functionality.
9. When a conflict cannot be resolved safely, retain the current feature,
   isolate the conflict, and require review.
10. Removing or materially changing this protected feature requires explicit
    authorization.

#### Feature Preservation During Future Merges

**Before merging upstream:**

- Read this preservation entry first.
- Identify all upstream changes touching the registered source files, tests,
  `config.example.yaml`, `frontend` submodule files, and `static/management.html`.
- Detect deletions, replacements, renames, or behavioral changes in the v8
  provider-group schema, synthesis, auth-index mapping, probe transport, and
  provider form logic.
- Identify potential conflicts with group-level proxy inheritance, key-level
  overrides, and static bundle generation.

**During merging:**

- Preserve provider-group `proxy-url` support and per-key override semantics.
- Integrate compatible upstream improvements without rewriting the local
  resolution rules.
- Use three-way merging for shared config/form/API files.
- Do not automatically choose upstream when a conflict involves protected local
  provider-proxy behavior.
- Require review for unresolved destructive conflicts.

**After merging:**

- Verify all registered source files still exist and integrate correctly.
- Run the feature-specific backend and frontend tests listed below.
- Verify provider-level proxy inheritance and key override behavior in the
  `/ai-providers` form and API payloads.
- Rebuild the frontend and copy `frontend/dist/index.html` to
  `static/management.html` if any frontend source changed.
- Update this preservation entry if legitimate changes were made, and record the
  merge outcome.


#### History

- **2026-12-28:** Initial implementation and registration. Added v8
  OpenAI-compatible provider-group proxy support, frontend provider-level proxy
  UI/normalization/serialization, probe inheritance, tests, documentation, and
  rebuilt management bundle.

#### Verification

Run these feature-focused checks after any upstream merge that touches registered
files:

```bash
cd /home/denny/Project/cpa/CLIProxyAPI
gofmt -l internal/config/config_types.go internal/config/config_normalization.go \
  internal/config/openai_compat_proxy_test.go internal/watcher/synthesizer/config.go \
  internal/watcher/synthesizer/openai_compat_proxy_test.go \
  internal/api/handlers/management/config_auth_index.go \
  internal/api/handlers/management/api_tools.go \
  internal/api/handlers/management/config_lists.go \
  internal/api/handlers/management/config_openai_compat_test.go \
  internal/watcher/diff/openai_compat.go \
  internal/watcher/diff/openai_compat_test.go internal/cmd/check_config.go
go test ./internal/config ./internal/watcher/diff ./internal/watcher/synthesizer \
  ./internal/api/handlers/management ./internal/cmd
go build -o /tmp/cpa-proxy-build-check ./cmd/server

cd /home/denny/Project/cpa/CLIProxyAPI/frontend
bun run type-check
bun test tests/connectionEditor.test.ts tests/providerDirectConnection.test.ts \
  tests/providerProbeProxy.test.ts tests/nativeConnectionForm.test.ts \
  tests/providerGroupsV8.test.ts tests/providerFormHints.test.ts \
  tests/localeParity.test.ts
bun run verify
```

Also confirm the served bundle matches the frontend build:

```bash
cd /home/denny/Project/cpa/CLIProxyAPI
cmp -s frontend/dist/index.html static/management.html
```

Expected behavior to verify manually or in browser:

- Editing an OpenAI-compatible provider on `/ai-providers` shows the provider
  Proxy URL and inheritance badge/tooltip.
- Saving a provider proxy writes `proxy-url` at the provider group.
- Keys without a key-level proxy inherit the provider proxy.
- Keys with an explicit proxy override it.
- Connectivity/model discovery uses the effective proxy.

---

### 3.15 Fork-kept legacy `/v0/management` routes (item 15) — HYBRID SURFACE

**Origin:** upstream `ac8a167c0` (`v8.2.0`) retired every built-in
`/v0/management` route; only plugin routes remained and retired paths return
`404`. The fork resolves that conflict with a **hybrid** surface: the upstream
retirement and its `retiredManagementRoutes` reservation stay in place, and
`registerManagementRoutes` additionally registers the small set of legacy
endpoints that cpauk/cpa-usage-keeper and the fork-only status panels still
call.

**Kept legacy routes (all behind the same management key middleware):**

| Method | Path |
| --- | --- |
| GET | `/v0/management/config` |
| GET, PUT, PATCH | `/v0/management/debug` |
| GET | `/v0/management/usage-queue` |
| GET | `/v0/management/auth-api-keys` |
| GET | `/v0/management/api-keys` |
| GET | `/v0/management/vertex-api-key` |
| GET | `/v0/management/gemini-api-key` |
| GET | `/v0/management/codex-api-key` |
| GET | `/v0/management/claude-api-key` |
| GET | `/v0/management/openai-compatibility` |
| GET | `/v0/management/interactions-api-key` |
| GET | `/v0/management/xai-api-key` |
| GET | `/v0/management/auth-files` |
| PATCH | `/v0/management/auth-files/status` |
| GET | `/v0/management/request-log-by-id/:id` |
| POST | `/v0/management/api-call` |
| GET | `/v0/management/status` (fork-only) |
| GET | `/v0/management/quota-status` (fork-only) |

Every other retired built-in `/v0/management` route returns `404` and stays
reserved for plugin conflict avoidance through `retiredManagementRoutes`.

**Files to preserve:**

- `internal/api/server_management.go` — the `FORK-ONLY` route block inside
  `registerManagementRoutes`, plus upstream's `retiredManagementRoutes` /
  `reservedManagementRouteKeys` / `pluginManagementNoRoute`.
- `internal/api/server_keeper_contract_test.go` — Keeper contract pins on the
  legacy routes.
- `internal/api/server_management_v8_plugin_routes_test.go` — `want` map lists
  the kept routes; the retired-route probe list must not include them.
- `internal/api/server_management_identity_test.go`, `internal/api/server_test.go`
  — retired-path probes use a still-retired route; the legacy usage-queue
  assertion uses `/v0/management/usage-queue`.
- `docs/management-api-v8.md` — "Fork-kept legacy routes" table.

**Loss mode:** an upstream merge that takes the plugin-only v0 route table, or
drops the `FORK-ONLY` block, makes `/v0/management/*` return `404` for the
keeper and status integrations. Restoring upstream's tests verbatim also
re-introduces assertions that these kept routes must 404.

**Verify after merge:**

```bash
grep -n 'FORK-ONLY: keep the legacy /v0/management' internal/api/server_management.go   # expect 1
grep -c 'mgmt\\.GET("/usage-queue"' internal/api/server_management.go                    # expect 1
go test ./internal/api/ -run 'TestKeeperContract|TestV0OnlyServesPluginRoutes|TestManagementServerIDAuthentication|TestManagementUsageRequiresManagementAuthAndPopsArray' -count=1
grep -c 'Fork-kept legacy routes' docs/management-api-v8.md                             # expect 1
```

- Rebuilding the frontend updates `static/management.html`.