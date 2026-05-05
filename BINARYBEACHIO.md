# bb-mattermost-fork — binarybeachio customizations of Mattermost

This file is the canonical contract between this fork and the binarybeachio platform repo. It exists so anyone (or any agent) on a fresh session can answer "what's customized, why, and how do I refresh from upstream" without reading code.

**Fork repo convention** (template — same shape for every Path B fork in binarybeachio, see `bb-plane-fork/BINARYBEACHIO.md` for the reference implementation):

```
upstream remote → original project on github.com (read-only, merge-source)
origin remote   → git.binarybeach.io/binarybeach/bb-<name>-fork (where we push)
github mirror   → github.com/binarybeachllc/bb-<name>-fork (push-mirror, off-site backup)

upstream branch  — clean mirror of upstream's default branch, never modified
main branch      — our customizations on top of latest upstream tag we've integrated
update/<v>       — short-lived integration branch when pulling a new upstream version
```

`git log main..upstream` = "upstream changes I haven't pulled in"
`git log upstream..main` = "binarybeachio's customizations"

---

## Upstream

| Field | Value |
|---|---|
| Project | Mattermost (Slack alternative — channel-based team chat) |
| Upstream repo | https://github.com/mattermost/mattermost |
| Upstream default branch | `master` |
| Currently integrated upstream version | **v11.6.1** (release commit `ffee10a`) |
| Edition | **Team Edition** (free; source-available — see License row below) |
| License | server source (when built from source, which we do): **AGPLv3**; `server/templates/`, `server/i18n/`, `server/public/`, `webapp/` and subdirs: **Apache 2.0** (explicit override per `LICENSE.txt`); compiled binaries from Mattermost Inc.: MIT (we don't use those — we build from source); `enterprise/` subdir: paywalled, NOT used (`BUILD_ENTERPRISE=false`). Multi-tenant SaaS hosting permitted under AGPLv3 §13 with the source-link prominent notice already shipped via `MM_TEAMSETTINGS_CUSTOMBRANDTEXT`. |

## Why we forked

Mattermost paywalls all "real" SSO (proper OIDC, SAML, LDAP) behind the **Entry/Professional/Enterprise** plans. Team Edition's only OAuth provider is GitLab — but the GitLab provider exposes its `AuthEndpoint`, `TokenEndpoint`, and `UserAPIEndpoint` as overridable config keys, so you can (and the community routinely does) point them at any OIDC provider.

The blocker is the userinfo response shape: the GitLab provider deserializes `id` as **int64**, while OIDC providers (Zitadel included) return the user identifier as the string-typed `sub` claim. Vanilla TE rejects the response with "user id can't be 0".

The Keycloak community works around this with a custom protocol mapper that emits a numeric `id` claim alongside `sub`. We rejected that because (a) the workaround pollutes the IdP with downstream-specific claims, and (b) it'd need to be reapplied to every Zitadel app for every Mattermost-like service.

This fork instead patches the GitLab provider to accept either `id` (GitLab) or `sub` (OIDC). Strictly additive — vanilla GitLab OAuth still works exactly as upstream — and saves us from paying ~$10/user/mo for Entry just to authenticate against our own Zitadel.

## What's customized (the inventory — keep current)

Patch surface grew during discovery. Mattermost has a cascading paywall: source compiles fine but the OAuth flow silently fails at three different gates. Each one is a small targeted patch; together they enable Zitadel SSO on TE without an Enterprise license. Aesthetic rebrand adds two more files. Platform-integration adds two new files (the BridgeBouncer + edge-identity validation middleware) plus a small mod each in `root.tsx`, `login.go`, and `handlers.go`. **Eight patched files + two new files total**, all backend or webapp `src/`.

## Position in the platform auth chain

Mattermost is a **Bucket 1 (native OIDC)** service in the binarybeachio platform architecture (`docs/architecture/01-platform-architecture.md`). The 3 backend SSO-unblocking patches below ENABLE Bucket 1 — Mattermost TE's GitLab provider rejects OIDC string-typed `sub` claims by default; the patches add a `Sub`-fallback path so Zitadel (or any other generic OIDC IdP) works as the userinfo source. Bridge involvement is minimal — `infrastructure/auth-bridge/src/adapters/mattermost.ts` is a thin redirect coordinator that 302s to `/oauth/gitlab/login` after enforcing the per-tenant email allowlist (modeled on `listmonk.ts`). Full migration plan + decision log: `docs/services/mattermost/migration-plan.md` (in the binarybeachio repo).

### SSO unblocking patches (3 files, backend Go)

| File | Change | Risk on upgrade |
|---|---|---|
| `server/channels/app/oauthproviders/gitlab/gitlab.go` | Add `Sub string` field to `GitLabUser`; change `IsValid()` to accept either `Id` or `Sub`; change `getAuthData()` to fall back to `Sub`; add `PreferredUsername` fallback in `userFromGitLabUser` for OIDC-only providers. **Rewrote `IsSameUser`** (mine.5) — upstream did `*string` POINTER comparison (always false for distinct `model.User` instances, dead code), now compares string content AND falls back to email-match for the Zitadel-recreate case so MM auto-heals `AuthData` on next sign-in instead of locking the user out forever. See feedback memory + debrief link in the function comment. **Strictly additive** elsewhere — vanilla GitLab still works. | **Low.** File changes ~1-2x/year upstream; our additions are appended fields and `else` branches; `IsSameUser` is a 3-line function rewrite isolated from upstream's other code. |
| `server/config/client.go` | Move `EnableSignUpWithGitLab` / `GitLabButtonColor` / `GitLabButtonText` OUT of the OpenId license block so the webapp client config exposes them in TE. The licensed block still sets the same values when license present (no-op re-set; left in place to minimize merge risk). | **Low.** This block churns rarely; conflicts would be obvious. |
| `server/channels/app/oauth.go` | `getSSOProvider` falls back to the original service-named provider when `openid` scope re-routes to a missing `ServiceOpenid` provider (Enterprise-only package). _(Earlier `&prompt=select_account` append was removed 2026-05-03 — redundant under the new platform auth architecture where oauth2-proxy edge already established the user's Zitadel session, so the second OIDC dance into Mattermost should be silent.)_ | **Low.** Single edit inside a narrow contiguous block. |

### Platform-integration patches (2 files new + 3 small mods)

| File | Change | Risk on upgrade |
|---|---|---|
| `webapp/channels/src/components/bb_bridge_bouncer/index.tsx` | **NEW FILE** (~90 LOC, webapp TS). On bare `/login`, hard-redirects to `bridge.binarybeach.io/handoff?app=mattermost`. Subpaths (`/login/desktop`, `/login/sso/saml`, `/login/gitlab/complete`) and `?recovery=1` fall through to native `LoginController`. Mirrors AP's BridgeBouncer pattern. | **None** — additive. |
| `webapp/channels/src/components/root/root.tsx` | One-line modification: the `Login` constant's lazy import target changes from `'components/login/login'` to `'components/bb_bridge_bouncer'`. Catches the SPA-internal navigation case that Traefik regex never sees. | **Low.** Single-line conflict surface; the surrounding lazy-import block churns rarely upstream. |
| `server/channels/web/bb_edge_identity.go` | **NEW FILE** (~150 LOC, backend Go). Per-app edge-identity validation middleware: compares the `_bb_edge_sub` marker cookie to the `X-Auth-Request-User` header injected by oauth2-proxy. On mismatch, revokes the MM session, clears both cookies, and 302s to `/login` (or 401-JSON for API paths). Three branches: header absent → pass-through (mobile bearer-token, dev); cookie absent → lazy-populate; mismatch → invalidate. Skip-paths enumerated for OAuth callbacks, healthcheck, webhooks, static assets. Per `docs/conventions/per-app-edge-identity-validation.md`. | **None** — additive. |
| `server/channels/app/login.go` | `AttachSessionCookies()` also sets the `_bb_edge_sub` marker cookie when `r.Header.Get("X-Auth-Request-User")` is non-empty. Set alongside the three existing MM session cookies (Token/User/Csrf) so the marker matches their domain/path/maxAge. AttachSessionCookies is the single choke-point all login pathways flow through (OAuth, SAML, magic-link, desktop-token, login API), so this single insertion covers every session mint. | **Low.** Additive block at the end of the function; the surrounding cookie-set lines are stable upstream. |
| `server/channels/web/handlers.go` | One-call insertion in `Handler.ServeHTTP()` between session-load and handler-dispatch: `if c.Err == nil && c.validateEdgeIdentity(w, r) { return }`. Guard runs after the existing token/CSRF/session-validation block so a valid app session that fails the edge check still triggers invalidate. | **Low.** Single-line insertion in a stable region. |

### Aesthetic rebrand patches (2 files, webapp TS)

| File | Change | Risk on upgrade |
|---|---|---|
| `webapp/channels/src/components/widgets/icons/login_gitlab_icon.tsx` | Replaced GitLab triangles SVG with `<img src='images/bb-logo.png'/>`. Component name + i18n key kept (`generic_icons.login.gitlab`) so upstream's button rendering and tests still match. | **Low.** Single component file; conflict surface trivial. |
| `webapp/channels/src/components/about_build_modal/about_build_modal.tsx` | (a) H3 product-name uses `config.SiteName` instead of hardcoded `'Mattermost'`. (b) Added a "Powered by Mattermost — source: github.com/binarybeachllc/bb-mattermost-fork (AGPL v3.0)" notice block above the existing `about-modal__notice`. Original Mattermost copyright + open-source-notice block left untouched. | **Low.** Both edits are additive/non-disruptive; the existing notice block is untouched so upstream merges of that section are clean. |

### New files (not patches — additions to the fork)

| File | Purpose |
|---|---|
| `webapp/channels/src/images/bb-logo.png` | Logo asset, copied from `binarybeachio/infrastructure/_shared/branding/bb-logo.png`. Used by the patched login icon component. |
| `Dockerfile.bb-local` (+ `.dockerignore`) | Two-stage build: compile patched server binary + patched webapp, then COPY both onto upstream `mattermost/mattermost-team-edition:11.6.1` image. |
| `docker-compose.bb-local.yml` | Local-test stack (postgres + mattermost), points at hosted Zitadel + R2. |
| `.env.bb-local{,.example}` | Local env (gitignored) with Zitadel client + R2 keys + rebrand strings. |

### Config-only rebrand (no source change required)

Driven entirely by env vars consumed at container start; no code patches:
- `MM_TEAMSETTINGS_SITENAME=BinaryBeach.io Chat` — propagates to ~21 `{siteName}` placeholders across the webapp
- `MM_TEAMSETTINGS_ENABLECUSTOMBRAND=true` + `MM_TEAMSETTINGS_CUSTOMBRANDTEXT=...` — login-page custom brand markdown carrying the AGPL §13 prominent notice
- `MM_GITLABSETTINGS_BUTTONTEXT="Sign in with binarybeach.io"` / `BUTTONCOLOR="#000000"` — SSO button label
- `MM_SUPPORTSETTINGS_ABOUTLINK=https://github.com/binarybeachllc/bb-mattermost-fork` — points the help-menu "About" link at the source repo

### Files explicitly NOT changed

- `server/public/model/gitlab.go` — `UserAuthServiceGitlab = "gitlab"` constant kept. Auth-service identifier stays `gitlab` everywhere (DB, mmctl, plugins) so the *internal* name never diverges from upstream — only the user-visible button text and icon are rebranded.
- `server/templates/*.html` — only 2 hardcoded "Mattermost" mentions, both in copyright/footer attribution where keeping the name is correct (proper credit per AGPL).
- `webapp/channels/src/i18n/en.json` (the 285 hardcoded mentions) — bulk replacement deferred. Most are admin-console/deep-menu/technical strings the user never sees; the user-facing surface is covered by the SiteName env + the two patched components above.
- `server/build/Dockerfile` — upstream's distribution Dockerfile. Untouched; we use our own `Dockerfile.bb-local`.

## Required runtime config

Set these on the patched mattermost container. The Zitadel-side OIDC application is described in `binarybeachio/docs/architecture/services-bootstrap.md` under the mattermost section (when added). Redirect URIs the Zitadel app must register:
- `http://localhost:8065/signup/gitlab/complete`
- `http://localhost:8065/login/gitlab/complete`
- `https://chat.binarybeach.io/signup/gitlab/complete`
- `https://chat.binarybeach.io/login/gitlab/complete`

```bash
MM_GITLABSETTINGS_ENABLE=true
MM_GITLABSETTINGS_ID=<zitadel-app-client-id>
MM_GITLABSETTINGS_SECRET=<zitadel-app-client-secret>
MM_GITLABSETTINGS_SCOPE="openid profile email"
MM_GITLABSETTINGS_AUTHENDPOINT=https://auth.binarybeach.io/oauth/v2/authorize
MM_GITLABSETTINGS_TOKENENDPOINT=https://auth.binarybeach.io/oauth/v2/token
MM_GITLABSETTINGS_USERAPIENDPOINT=https://auth.binarybeach.io/oidc/v1/userinfo
MM_GITLABSETTINGS_DISCOVERYENDPOINT=""
MM_GITLABSETTINGS_BUTTONTEXT="Sign in with binarybeach.io"
MM_GITLABSETTINGS_BUTTONCOLOR="#000000"

# File storage (Cloudflare R2 — see binarybeachio _shared/.env.r2 for keys)
MM_FILESETTINGS_DRIVERNAME=amazons3
MM_FILESETTINGS_AMAZONS3BUCKET=binarybeach-chat
MM_FILESETTINGS_AMAZONS3REGION=auto
MM_FILESETTINGS_AMAZONS3ENDPOINT=<r2-account-id>.r2.cloudflarestorage.com
MM_FILESETTINGS_AMAZONS3ACCESSKEYID=<R2_ACCESS_KEY_ID>
MM_FILESETTINGS_AMAZONS3SECRETACCESSKEY=<R2_SECRET_ACCESS_KEY>
MM_FILESETTINGS_AMAZONS3SSL=true
MM_FILESETTINGS_AMAZONS3SIGNV2=false
MM_FILESETTINGS_AMAZONS3SSE=false   # critical — R2 doesn't implement SSE-S3
```

In Mattermost's System Console (after first admin signup):
- Authentication → GitLab → confirm Enable = true (env writes config.json on first start, but verifying in the UI catches drift)
- Site Configuration → Customization → Site Name = "binarybeach.io Chat" (rebrand surface; also configurable via `MM_TEAMSETTINGS_SITENAME`)

## Refresh from upstream — the procedure

When a new Mattermost release lands and we want to integrate:

```bash
git fetch upstream
# Sync the upstream mirror branch (never touched by us)
git switch upstream
git reset --hard <new-tag>          # e.g. v11.7.0
git push origin upstream

# Integration branch
git switch main
git switch -c update/v11.7.0
git merge upstream                   # most likely conflict: oauthproviders/gitlab/gitlab.go
# If gitlab.go conflicts, hand-resolve preserving the Sub field, IsValid
# fallback, getAuthData fallback, and PreferredUsername fallback. The
# `binarybeachio:` comment markers in the file flag every line we own.
# Run all tests, hand-test the OIDC flow against staging Zitadel.
# Once happy:
git switch main
git merge --ff-only update/v11.7.0
git branch -d update/v11.7.0
git push origin main

# Then rebuild + tag + push images (see "Build" below)
# Then in binarybeachio repo: bump tag in infrastructure/mattermost/docker-compose.yml
# Then: py infrastructure/_shared/bootstrap.py to trigger the Coolify deploy
```

## Build — which images to rebuild and how

Per binarybeachio architecture doc §7.4 ("only rebuild what we touched"), this fork only touches the server binary. The official `mattermost-team-edition:11.6.1` image already carries the prebuilt webapp, distroless runtime, and prepackaged plugins — we layer our patched binary on top.

| Image | Customized? | Source | Build target |
|---|---|---|---|
| `mattermost-team-edition` | YES (binary only) | upstream `mattermost/mattermost-team-edition:<tag>` + our `Dockerfile.bb-local` | `git.binarybeach.io/binarybeach/mattermost-team-edition:v11.6.1-mine.<n>` |
| webapp | no | already in upstream image | (no rebuild) |
| prepackaged plugins | no | already in upstream image | (no rebuild) |

Tag scheme per architecture §6 #7: `<upstream-version>-mine.<n>`. Push immutable tag + `:latest`:

```bash
# from C:\Users\maxwe\GitHubRepos\bb-mattermost-fork
docker build -f Dockerfile.bb-local \
  -t git.binarybeach.io/binarybeach/mattermost-team-edition:v11.6.1-mine.1 \
  -t git.binarybeach.io/binarybeach/mattermost-team-edition:latest .
docker push git.binarybeach.io/binarybeach/mattermost-team-edition:v11.6.1-mine.1
docker push git.binarybeach.io/binarybeach/mattermost-team-edition:latest
```

`mine.<n>` resets to `mine.1` on every upstream version bump; increments per local rebuild within the same upstream version.

For local-only test image (no Forgejo push):

```bash
docker build -f Dockerfile.bb-local -t mattermost-team-edition:bb-local .
docker compose -f docker-compose.bb-local.yml --env-file .env.bb-local up -d
```

## Tag history

Each `mine.<n>` corresponds to a single committed change set in this fork. The infrastructure-side tag pin lives in `binarybeachio/infrastructure/mattermost/.env`.

| Tag | Date | Change | Source commit |
|---|---|---|---|
| `v11.6.1-mine.1` | 2026-04-29 | Initial fork: SSO unblocking (3 backend Go files) + aesthetic rebrand (2 webapp TS files) + AGPL §13 prominent notice via `MM_TEAMSETTINGS_CUSTOMBRANDTEXT`. | `7b5b890a` |
| `v11.6.1-mine.3` | 2026-05-03 | BridgeBouncer integration for the platform auth chain. New `bb_bridge_bouncer/index.tsx` catches SPA-side `/login` navigation and routes through `bridge.binarybeach.io`. Also drops `&prompt=select_account` on the IdP auth URL — redundant under the new edge architecture. (Squashed `mine.2` doc-only narrative; never built.) | `9a764745` |
| `v11.6.1-mine.4` | 2026-05-04 | Edge-identity validation per `docs/conventions/per-app-edge-identity-validation.md`. Marker cookie `_bb_edge_sub` set at `AttachSessionCookies()`; middleware in new `bb_edge_identity.go` compares cookie to `X-Auth-Request-User` on every authenticated request, invalidates on mismatch. | `529b3285d8` |
| `v11.6.1-mine.5` | **dev — not yet built/deployed** | Rewrote `oauthproviders/gitlab/gitlab.go::IsSameUser` to (a) fix the upstream pointer-equality bug that made the strict-match path dead code, and (b) add an email-match fallback so MM auto-heals `users.authdata` when a Zitadel user is deleted-and-recreated (instead of permanently locking them out behind the "already attached to email" error). Reproduced + diagnosed 2026-05-05 against the recreated `mgpauly` Zitadel user. See debrief at `docs/services/auth-bridge/session-debrief-2026-05-04-edge-validation-and-logout.md`. | (uncommitted at time of writing — current main) |

## License compliance

Mattermost server is **MIT-licensed** (`LICENSE.txt` at repo root). MIT requires only that the copyright notice be preserved — far less onerous than Plane's AGPL. Compliance for binarybeachio:

1. Upstream `LICENSE.txt` is preserved in the fork (no edits).
2. The patched `gitlab.go` retains the upstream copyright header.
3. Forgejo source mirror at `git.binarybeach.io/binarybeach/bb-mattermost-fork` is public-readable.
4. GitHub push-mirror at `github.com/binarybeachllc/bb-mattermost-fork` is the off-site copy.

No AGPL §13 footer-link obligation here — MIT doesn't require source notice to network users.

(The bundled `prepackaged_plugins/` in the upstream image carry their own licenses — none of which we touch. The `enterprise/` subdirectory in the upstream repo is Mattermost's commercial code and is excluded by `BUILD_ENTERPRISE=false` in our build; we never compile or distribute it.)

## Test plan (manual, until we have CI)

1. **Local build smoke**: `docker build -f Dockerfile.bb-local -t mattermost-team-edition:bb-local .` succeeds.
2. **Local stack**: `docker compose -f docker-compose.bb-local.yml --env-file .env.bb-local up -d` brings up postgres + mattermost healthy.
3. **First-admin signup**: visit `http://localhost:8065`, sign up with break-glass admin (`maxwell.pauly@binarybeach.tech`). Becomes first admin.
4. **OIDC flow (new user)**: log out, click "Sign in with binarybeach.io", redirected to `auth.binarybeach.io`, log in as a non-admin Zitadel user, redirected back, account auto-provisioned, signed in.
5. **OIDC flow (re-login)**: log out, sign in again with same Zitadel user → matched by AuthData (the `sub`), same Mattermost user.
6. **Fallback regression**: temporarily replace `MM_GITLABSETTINGS_AUTHENDPOINT` with a real GitLab URL + a real GitLab OAuth app → vanilla GitLab login should still work (proves the additive patch hasn't broken upstream's path).
7. **R2 file upload (small)**: in a channel, drag-drop a 1KB image → should upload, render thumbnail, downloadable.
8. **R2 file upload (multipart)**: upload a 50MB file. **This is the canonical R2 smoke test** — surfaces the historical CRC32C/multipart bug ([forum #15584](https://forum.mattermost.com/t/cloudflare-r2-upload-fail-crc32c-not-implemented/15584)). If it succeeds, the bug is gone. If it fails, fall back to alternative storage (Hetzner Object Storage or Backblaze B2) for production.
9. **Production deploy** (when ready): bump tag in binarybeachio `infrastructure/mattermost/docker-compose.yml` → `py infrastructure/_shared/bootstrap.py` → verify on `https://chat.binarybeach.io`.

## Known risks

- **Upstream may eventually remove GitLab OAuth from TE** — Mattermost has signaled this in [forum 25855](https://forum.mattermost.com/t/gitlab-oauth-on-new-releases-and-entry-edition-website-question/25855). Pin the upstream tag and watch release notes per upgrade. If GitLab support is removed, the patch surface grows: we'd need to register a new `oauthproviders/zitadel` package and add a new `UserAuthServiceZitadel` constant. Estimate: 3-4 files, ~150 LOC.
- **R2 CRC32C/multipart**: see test step 8. Risk is bounded by the smoke test — failure is recoverable by switching storage backends.
- **Custom binary skips Mattermost's GPG-signed plugin verification**: prepackaged plugins from the upstream image are still signature-checked at runtime (Mattermost's behavior, not ours). If we ever fork a plugin too, plugin signing becomes a separate concern.
