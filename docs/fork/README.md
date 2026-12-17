# OpenTickly fork (DaveyS)

Personal fork of [CorrectRoadH/OpenTickly](https://github.com/CorrectRoadH/OpenTickly) running at https://tickly.dssystems.nl.

The `custom` branch is always **one upstream release tag plus our `custom:` commits on top**. It is never based on upstream `main`. Fork docs live in `docs/fork/` only, so they never conflict with upstream docs.

- Image: `ghcr.io/daveys/opentickly:custom` (rollback tags: `custom-<short-sha>`)
- Image version label: `<base tag>-custom.<short-sha>`, for example `v0.8.0-custom.ddf4fed7`
- Base tag: `git describe --tags --abbrev=0 --match 'v*' --exclude '*-nightly*' custom` (now `v0.8.0`; before 17 Dec 2026 `v0.4.9`, kept on branch `custom-v0.4.9-backup`)
- Deploying: [DEPLOY.md](DEPLOY.md). Updating to a new upstream release: [UPDATING.md](UPDATING.md).

## What the fork changes

Almost all frontend. Small Go changes in the OAuth server (section 7) and the Toggl import (section 9). No database schema and no `openapi/` files, so upstream migrations keep working.

### Typed durations: upstream

Since `v0.5.0` upstream has typed durations in the manual bar and the entry editor: `25` is 25 minutes, `1.5` is 1.5 hours, `1:30` is h:mm, and `1h`, `1h 30m`, `25m` add up. The fork's own parser and its Dutch units (`1u`) were dropped in favour of upstream's on 17 Dec 2026. The fork only changes how the field behaves on focus (below).

### 1. Hidden sidebar items (`custom: hide unused sidebar items`, `custom: hide sidebar items in the shell, not in the nav list`)

Hidden: Approvals, Members, Audit Log, Subscription, Goals, Import, Billable rates. The list is in `apps/website/src/custom/hidden-nav.ts`; `AppShell.tsx` applies it to upstream's navigation list, so upstream's own member filtering in `shell-navigation.ts` stays untouched. Only the menu entries are hidden; every page is still reachable by URL. Do not hide `settings`: the shell renders the last section as the admin section. The mobile layout has its own tab bar (Timer, Calendar, Report, Me) and is not affected.

### 2. Manual mode toggle and list-only timer page (`custom: manual mode toggle and list-only timer page`)

- The button that switches the timer bar between timer and manual mode is back (upstream removed it in `bc6975da`). It sits left of the play button, or left of the date in manual mode, and is hidden while a timer runs.
- The desktop timer page only shows the list view. The Calendar/List/Timesheet switcher is gone, and a stored calendar or timesheet preference falls back to the list. The allowed views are in `apps/website/src/custom/timer-view.ts` (`FORK_TIMER_VIEWS`); add `"calendar"` or `"timesheet"` back there and the switcher returns with those views. The mobile calendar tab is upstream's and stays.

### 3. Small fixes (`custom: empty manual bar and duplicate project name message`)

- The manual bar opens at 0:00:00 instead of 24:00:00. Upstream rolls the stop to the next day when stop time equals start time; the fork only does that when the stop is earlier than the start.
- Creating a project whose name already exists (also archived ones; names are unique per workspace, case-insensitive) says "Project name already exists" instead of the backend's bare "Bad Request" (`custom/project-save-error.ts`).

### 4. Durations only, bar empties right away (`custom: durations only, manual bar empties right away`)

- No clock times on the desktop timer page. The manual bar shows one date button and the duration; an entry ends now on the chosen date (or at the same moment of another day). List rows show only the duration. The switch is `SHOW_CLOCK_TIMES` in `custom/clock-times.ts`. The entry editor and the mobile layout still show start and stop times.
- After adding an entry the bar empties at once (description, project, tags, billable and duration). If saving fails, the bar gets its contents back with an error, unless something new was already typed (`custom/ManualEntryComposer.tsx`).
- The manual bar uses theme colours, so the duration stays readable in the light theme.

### 5. Duration field empties on click (`custom: empty the duration field on click`)

Clicking any duration field (manual bar, entry editor, mobile) empties it and shows the current duration as placeholder, so the cursor never lands between the zeros of `0:00:00`. Leaving it empty keeps the current duration. This changes upstream's `DurationInput.tsx` (upstream selects the text instead).

### 6. MCP sign-in past the service worker (`custom: let the MCP OAuth endpoints past the service worker`)

Upstream bug in v0.8.0: the service worker answers every browser navigation outside its list of server paths with the app shell, and that list lacks the MCP OAuth endpoints. Connecting Claude then ends on the app's "Page not found" at `/oauth/authorize`. `apps/website/src/sw/routing.ts` now also leaves `/oauth/authorize|token|register|revoke`, `/.well-known/oauth-*` and `/mcp` to the server (the same list as the dev proxy in `vite.config.ts`); `/oauth/consent` stays an app page. Test: `custom/sw-oauth-routing.test.ts`. Drop this commit once upstream's `routing.ts` covers these paths.

### 7. Claude accepted as an OAuth client (`custom: accept MCP clients that declare extra grant types`)

Upstream bug in v0.8.0: a client metadata document may only list the grant types `authorization_code` and `refresh_token`. claude.ai's document also lists `urn:ietf:params:oauth:grant-type:jwt-bearer`, so `/oauth/authorize` answered "The application's client_id is not valid." Now a client only needs `authorization_code` (or no `grant_types` at all); grant types the server does not support are ignored. That is safe because the token endpoint only grants `authorization_code` and `refresh_token`. Change: `supportsAuthorizationCode` in `apps/backend/internal/oauthserver/domain/client.go`; test: `domain/custom_claude_client_test.go` (with claude.ai's real document). Run Go tests with `mise exec -- go test ./apps/backend/internal/oauthserver/...`. Drop this commit once upstream accepts claude.ai's document.

### 8. Build and docs (`custom: image workflow and fork docs`, `custom: record server paths and first deploy`)

`.github/workflows/custom-image.yml` builds the image on every push to `custom` and pushes it to GHCR, plus these docs.

### 9. Same-named projects of different clients (`custom: keep same-named projects of different clients apart`)

Upstream bug in v0.8.0: Toggl allows one project called "Algemeen" per client, but OpenTickly allows a project name, and a task name, only once per workspace (unique indexes `catalog_projects_workspace_name_key` and `catalog_tasks_workspace_name_key`). The CSV import looked projects up by name only, so every client's "Algemeen" entries ended up under the first client's "Algemeen", without an error. The archive import did the same and also overwrote that project's client with the last one it saw.

Without changing the schema, the fork gives a same-named project of another client the client in its name, as you would type it by hand: "Algemeen" (Happy Kids) and "Algemeen (Arx Groep)", or "Algemeen (no client)". Tasks follow the same rule within their project: "Overleg (Arx Groep)", and otherwise "Overleg (<project>)". The import reuses a project or task that already carries one of these names for the right client, so a project made by hand is found too. The rule is in `apps/backend/internal/custom/clientscope/names.go`; tests in `apps/backend/internal/importing/infra/postgres/custom_client_scoped_import_test.go`. Run Go tests with `mise exec -- go test ./apps/backend/internal/importing/... ./apps/backend/internal/custom/...`.

Data imported before this fix: [REPAIR-CLIENT-PROJECTS.md](REPAIR-CLIENT-PROJECTS.md), the one-off `opentoggl repair-client-projects` command (dry run by default; code in `apps/backend/internal/custom/clientrepair/`).

Drop this commit once upstream keeps project names unique per client (and task names per project); the repair command can go with it after it has run.

### Dropped on the move to v0.8.0

Upstream now ships these itself, so the fork commits were dropped: the typed duration parser and editor fields (upstream #179), loading every page of the project list (our upstream PR #178), and the project picker search field getting focus (upstream #159, which also closes the picker when focus leaves it).

## Upstream files touched

These are the possible merge conflict points when rebasing. Everything else is in new files.

| File | Change |
| --- | --- |
| `apps/website/src/app/AppShell.tsx` | One import; `shellNavigationItems(...)` wrapped in `withoutHiddenNavItems(...)` |
| `apps/website/src/features/tracking/ManualModeComposer.tsx` | `showClockTimes` prop: without clock times one `DatePickerButton` (`manual-date-button`) replaces the start/stop inputs, date buttons and arrow; `text-white`/`border-white` classes replaced by theme variables; `stopTime <= startTime` → `stopTime < startTime` |
| `apps/website/src/features/tracking/DurationInput.tsx` | Focus sets the draft to `""` with `placeholder={display}`; an empty draft counts as unchanged |
| `apps/website/src/features/tracking/TimerComposerBar.tsx` | Imports; `<TimerInputModeToggle />` before the manual composer; `ManualEntryComposer` instead of `ManualModeComposer`; `onAddTimeEntry` returns the `mutateAsync` promise |
| `apps/website/src/features/tracking/ListEntryRow.tsx` | One import; the time range renders only when `SHOW_CLOCK_TIMES` is true |
| `apps/website/src/features/tracking/store/timer-view-store.ts` | One import; `view` passes through `forkTimerView(...)` in the initial state, the stored value and `setView` |
| `apps/website/src/pages/shell/WorkspaceTimerPage.tsx` | `ViewTabGroup`/`ViewTab` block replaced by `<ForkViewTabs ... />`; imports adjusted |
| `apps/backend/internal/oauthserver/domain/client.go` | Grant type check `subset(..., authorization_code, refresh_token)` replaced by `supportsAuthorizationCode(...)`; unused `grantRefreshToken` constant removed |
| `apps/website/src/sw/routing.ts` | `SERVER_PATH_PATTERN` for the MCP OAuth endpoints, checked at the start of `isAppNavigationPath` |
| `apps/website/src/pages/projects/ProjectEditorDialog.tsx` | Error toast uses `projectSaveErrorMessage(...)`; import swapped |
| `apps/backend/internal/importing/infra/postgres/time_entries_import.go` | `resolveProject` and `resolveTask` look up and name through `clientscope` (project per client, task per project); `resolveProject` takes the client name |
| `apps/backend/internal/importing/infra/postgres/archive_import.go` | `ensureProject`: names through `clientscope`, the by-name lookup no longer overwrites another client's project; `insertScopedProject`/`insertProjectWithID` take the name |
| `apps/backend/main.go` | One import; `case clientrepair.CommandName` in `run` |

New files: everything in `apps/website/src/custom/` (`hidden-nav.ts`, `timer-view.ts`, `ForkViewTabs.tsx`, `TimerInputModeToggle.tsx`, `ManualEntryComposer.tsx`, `clock-times.ts`, `project-save-error.ts` and their tests, including `duration-input-focus.test.tsx` and `sw-oauth-routing.test.ts`), `apps/backend/internal/oauthserver/domain/custom_claude_client_test.go`, `apps/backend/internal/custom/` (`clientscope`, `clientrepair`), `apps/backend/internal/importing/infra/postgres/custom_client_scoped_import_test.go`, `e2e/custom-typed-duration.spec.ts`, `e2e/custom-project-name-taken.spec.ts`, `.github/workflows/custom-image.yml`, `docs/fork/*`.

No upstream test file was changed. Because the desktop calendar and timesheet views are gone, upstream e2e specs that switch views fail on this branch (most of `e2e/timer-page.spec.ts`, `e2e/time-entry-editor.spec.ts` and `VAL-CROSS-001/002` in `e2e/app-shell.spec.ts`); that is expected. The fork's CI runs only `check` and the unit tests.

## Decisions taken (confirmed by Davey)

1. A bare number means minutes (`25` = 25 minutes), `1:25` is h:mm, `1h 30m` works. Dutch units are not needed (17 Dec 2026), so upstream's parser is used.
2. A typed duration in the manual bar ends the entry now, on the chosen date.
3. Hidden sidebar items: approvals, members, auditLog, subscription, goals, import, billableRates.
4. Timer page: list view only, with the manual/automatic toggle (7 Dec 2026).
5. Durations only on the timer page, no clock times; the bar empties right away after adding (8 Dec 2026).
6. Keep the fork's own fixes on top of each new upstream release (17 Dec 2026).
7. The MCP endpoint (`/mcp`, since `v0.6.0`) is wanted, so Claude can build client reports from the time entries (17 Dec 2026).
8. Image built for `linux/amd64` (VPS is `x86_64`).

## Repository setup

- Remotes: `origin` = `DaveyS/OpenTickly`, `upstream` = `CorrectRoadH/OpenTickly`.
- The local clone authenticates pushes with the `DaveyS` gh account through a repo-local credential helper (`git config --get-all credential.https://github.com.helper`), so the active gh account can stay `UlumaOnline`.
- GitHub Actions in the fork: only `Custom image` is enabled. All upstream workflows are disabled (they would otherwise try to release, deploy or run nightlies).
