# OpenTickly fork (DaveyS)

Personal fork of [CorrectRoadH/OpenTickly](https://github.com/CorrectRoadH/OpenTickly) running at https://tickly.dssystems.nl.

The `custom` branch is always **one upstream release tag plus our `custom:` commits on top**. It is never based on upstream `main`. Fork docs live in `docs/fork/` only, so they never conflict with upstream docs.

- Image: `ghcr.io/daveys/opentickly:custom` (rollback tags: `custom-<short-sha>`)
- Image version label: `<base tag>-custom.<short-sha>`, for example `v0.10.1-custom.ddf4fed7`
- Base tag: `git describe --tags --abbrev=0 --match 'v*' --exclude '*-nightly*' custom` (now `v0.10.1`; before 29 Dec 2026 `v0.10.0`, kept on branch `custom-v0.10.0-backup`; before 21 Dec 2026 `v0.8.0`, kept on branch `custom-v0.8.0-backup`; before 17 Dec 2026 `v0.4.9`, kept on branch `custom-v0.4.9-backup`)
- Deploying: [DEPLOY.md](DEPLOY.md). Updating to a new upstream release: [UPDATING.md](UPDATING.md).

## What the fork changes

Frontend only. No Go code, no database schema, no `openapi/` files, so upstream migrations keep working.

### Typed durations: upstream

Since `v0.5.0` upstream has typed durations in the manual bar and the entry editor: `25` is 25 minutes, `1.5` is 1.5 hours, `1:30` is h:mm, and `1h`, `1h 30m`, `25m` add up. The fork's own parser and its Dutch units (`1u`) were dropped in favour of upstream's on 17 Dec 2026. The fork only changes how the field behaves on focus (below).

### 1. Hidden sidebar items (`custom: hide unused sidebar items`, `custom: hide sidebar items in the shell, not in the nav list`)

Hidden: Approvals, Members, Audit Log, Subscription, Goals, Import, Billable rates. The list is in `apps/website/src/custom/hidden-nav.ts`; `AppShell.tsx` applies it to upstream's navigation list, so upstream's own member filtering in `shell-navigation.ts` stays untouched. Only the menu entries are hidden; every page is still reachable by URL. Do not hide `settings`: the shell renders the last section as the admin section. The mobile layout has its own tab bar (Timer, Calendar, Report, Me) and is not affected.

### 2. Manual mode toggle and list-only timer page (`custom: manual mode toggle and list-only timer page`)

- The button that switches the timer bar between timer and manual mode is back (upstream removed it in `bc6975da`). It sits left of the play button, or left of the date in manual mode, and is hidden while a timer runs.
- The desktop timer page only shows the list view. The Calendar/List/Timesheet switcher is gone, and a stored calendar or timesheet preference falls back to the list. The allowed views are in `apps/website/src/custom/timer-view.ts` (`FORK_TIMER_VIEWS`); add `"calendar"` or `"timesheet"` back there and the switcher returns with those views. The mobile calendar tab is upstream's and stays.

### 3. Small fixes (`custom: empty manual bar and duplicate project name message`)

- The manual bar opens at 0:00:00 instead of 24:00:00. Upstream rolls the stop to the next day when stop time equals start time; the fork only does that when the stop is earlier than the start.
- Creating a project whose name already exists for that client (also archived ones; since `v0.9.0` names are unique per client, case-insensitive) says "Project name already exists" instead of the backend's bare "Bad Request" (`custom/project-save-error.ts`).

### 4. Durations only, bar empties right away (`custom: durations only, manual bar empties right away`)

- No clock times on the desktop timer page. The manual bar shows one date button and the duration; an entry ends now on the chosen date (or at the same moment of another day). List rows show only the duration. The switch is `SHOW_CLOCK_TIMES` in `custom/clock-times.ts`. The entry editor and the mobile layout still show start and stop times.
- After adding an entry the bar empties at once (description, project, tags, billable and duration). If saving fails, the bar gets its contents back with an error, unless something new was already typed (`custom/ManualEntryComposer.tsx`).
- The manual bar uses theme colours, so the duration stays readable in the light theme.

### 5. Duration field empties on click (`custom: empty the duration field on click`)

Clicking any duration field (manual bar, entry editor, mobile) empties it and shows the current duration as placeholder, so the cursor never lands between the zeros of `0:00:00`. Leaving it empty keeps the current duration. This changes upstream's `DurationInput.tsx` (upstream selects the text instead).

### 6. Full project names in the list (`custom: show full project names in the timer list`)

The project label in a list row may use up to 60% of the description column (at least 260px) instead of upstream's fixed 260px, so "drbrowns.nl" and "drbrowns.be" can be told apart. When a row is too narrow, the client and task are cut off before the project.

### 7. Build and docs (`custom: image workflow and fork docs`, `custom: record server paths and first deploy`)

`.github/workflows/custom-image.yml` builds the image on every push to `custom` and pushes it to GHCR, plus these docs.

### Dropped on the move to v0.8.0

Upstream now ships these itself, so the fork commits were dropped: the typed duration parser and editor fields (upstream #179), loading every page of the project list (our upstream PR #178), and the project picker search field getting focus (upstream #159, which also closes the picker when focus leaves it).

### Dropped on the move to v0.10.0

Our upstream PRs #197 and #198 were merged into `v0.9.0`, so these fork commits were dropped (they stay on `custom-v0.8.0-backup`):

- `custom: let the MCP OAuth endpoints past the service worker` and `custom: accept MCP clients that declare extra grant types` (Claude's MCP sign-in).
- `custom: keep same-named projects of different clients apart`, with the one-off `repair-client-projects` command. The fork solved it by adding the client to the name ("Algemeen (Arx Groep)"); upstream lets each client have its own "Algemeen", like Toggl. The projects and tasks the fork had renamed got their plain names back on 21 Dec 2026 (see DEPLOY.md). `REPAIR-CLIENT-PROJECTS.md` describes that old repair.

## Upstream files touched

These are the possible merge conflict points when rebasing. Everything else is in new files.

| File | Change |
| --- | --- |
| `apps/website/src/app/AppShell.tsx` | One import; `shellNavigationItems(...)` wrapped in `withoutHiddenNavItems(...)` |
| `apps/website/src/features/tracking/ManualModeComposer.tsx` | `showClockTimes` prop: without clock times one `DatePickerButton` (`manual-date-button`) replaces the start/stop inputs, date buttons and arrow; `text-white`/`border-white` classes replaced by theme variables; `stopTime <= startTime` → `stopTime < startTime` |
| `apps/website/src/features/tracking/DurationInput.tsx` | Focus sets the draft to `""` with `placeholder={display}`; an empty draft counts as unchanged |
| `apps/website/src/features/tracking/TimerComposerBar.tsx` | Imports; `<TimerInputModeToggle />` before the manual composer; `ManualEntryComposer` instead of `ManualModeComposer`; `onAddTimeEntry` returns the `mutateAsync` promise |
| `apps/website/src/features/tracking/list-view-inline-editors.tsx` | `ListRowProjectPicker` classes only: `max-w-[max(260px,60%)]` on the wrapper, `max-w-full` on the button, `shrink-[9999]` on the task and client |
| `apps/website/src/features/tracking/ListEntryRow.tsx` | One import; the time range renders only when `SHOW_CLOCK_TIMES` is true |
| `apps/website/src/features/tracking/store/timer-view-store.ts` | One import; `view` passes through `forkTimerView(...)` in the initial state, the stored value and `setView` |
| `apps/website/src/pages/shell/WorkspaceTimerPage.tsx` | `ViewTabGroup`/`ViewTab` block replaced by `<ForkViewTabs ... />`; imports adjusted |
| `apps/website/src/pages/projects/ProjectEditorDialog.tsx` | Error toast uses `projectSaveErrorMessage(...)`; import swapped |

New files: everything in `apps/website/src/custom/` (`hidden-nav.ts`, `timer-view.ts`, `ForkViewTabs.tsx`, `TimerInputModeToggle.tsx`, `ManualEntryComposer.tsx`, `clock-times.ts`, `project-save-error.ts` and their tests, including `duration-input-focus.test.tsx` and `list-project-label.test.tsx`), `e2e/custom-typed-duration.spec.ts`, `e2e/custom-project-name-taken.spec.ts`, `.github/workflows/custom-image.yml`, `docs/fork/*`.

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
9. Same-named projects of different clients keep the plain name, as in Toggl (upstream since `v0.9.0`); the fork's "(client)" names were renamed back (21 Dec 2026).

## Repository setup

- Remotes: `origin` = `DaveyS/OpenTickly`, `upstream` = `CorrectRoadH/OpenTickly`.
- The local clone authenticates pushes with the `DaveyS` gh account through a repo-local credential helper (`git config --get-all credential.https://github.com.helper`), so the active gh account can stay `UlumaOnline`.
- GitHub Actions in the fork: only `Custom image` is enabled. All upstream workflows are disabled (they would otherwise try to release, deploy or run nightlies).
