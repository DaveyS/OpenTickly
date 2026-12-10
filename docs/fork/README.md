# OpenTickly fork (DaveyS)

Personal fork of [CorrectRoadH/OpenTickly](https://github.com/CorrectRoadH/OpenTickly) running at https://tickly.dssystems.nl.

The `custom` branch is always **one upstream release tag plus our `custom:` commits on top**. It is never based on upstream `main`. Fork docs live in `docs/fork/` only, so they never conflict with upstream docs.

- Image: `ghcr.io/daveys/opentickly:custom` (rollback tags: `custom-<short-sha>`)
- Image version label: `<base tag>-custom.<short-sha>`, for example `v0.4.9-custom.7d41cbd5`
- Base tag: `git describe --tags --abbrev=0 --match 'v*' --exclude '*-nightly*' custom` (first base: `v0.4.9`)
- Deploying: [DEPLOY.md](DEPLOY.md). Updating to a new upstream release: [UPDATING.md](UPDATING.md).

## What the fork changes

Frontend only. No Go code, no database schema, no `openapi/` files, so upstream migrations keep working.

### 1. Typed durations (`custom: typed duration input in manual composer and editor`)

Type a duration instead of setting start and stop times.

| Input | Meaning |
| --- | --- |
| `25` | 25 minutes (a bare number is minutes) |
| `25m`, `25 min`, `25 minutes` | 25 minutes |
| `1h25m`, `1h 25 m`, `1h25` | 1 hour 25 minutes |
| `1:25` | 1 hour 25 minutes (h:mm) |
| `0:25:00` | 25 minutes (h:mm:ss) |
| `1.5h`, `1,5h` | 1 hour 30 minutes |
| `1u`, `1 uur`, `15 min` | Dutch unit words work too |

- **Manual entry bar** (timer bar in manual mode): the duration next to the plus button is a text field. A typed duration ends at the stop time you set by hand, or **now** if you did not touch the stop time, and moves the start back (also across midnight). Enter adds the entry right away, so the flow is: type a description, click the duration, type `25`, Enter. Invalid input gets a red border and changes nothing. The bar's time fields have minute precision, so durations are rounded to whole minutes there.
- **Clicking a duration field empties it**, with the current duration as grey placeholder, so the cursor never lands between the digits of `0:00:00`. Leaving it empty (blur, Escape) keeps the current duration; Enter on an empty field acts as Enter on the unchanged value. This applies to the manual bar and both entry editors.
- **Entry editor** (desktop dialog and mobile editor): for stopped entries the duration is editable. It keeps the start and moves the stop. Running entries stay read-only.
- The timesheet grid keeps upstream's own rule (bare number = hours).

### 2. Hidden sidebar items (`custom: hide unused sidebar items`)

Hidden: Approvals, Members, Audit Log, Subscription, Goals, Import, Billable rates. The list is in `apps/website/src/custom/hidden-nav.ts`. Only the menu entries are hidden; every page is still reachable by URL and nothing was deleted. Do not hide `settings`: the shell renders the last section as the admin section. The mobile tab bar has its own list without these items.

### 3. Manual mode toggle and list-only timer page (`custom: manual mode toggle and list-only timer page`)

- The button that switches the timer bar between timer and manual mode is back (upstream removed it in `bc6975da`). It sits left of the play button, or left of the start time in manual mode, and is hidden while a timer runs. Manual mode is where the typed duration field lives.
- The timer page only shows the list view. The Calendar/List/Timesheet switcher is gone, and a stored calendar or timesheet preference falls back to the list. The allowed views are in `apps/website/src/custom/timer-view.ts` (`FORK_TIMER_VIEWS`); add `"calendar"` or `"timesheet"` back there and the switcher returns with those views.

### 4. Small fixes (`custom: empty manual bar and duplicate project name message`)

- The manual bar opens at 0:00:00 instead of 24:00:00. Upstream rolled the stop to the next day when stop time equalled start time; the fork only does that when the stop is earlier than the start, so a 24-hour entry can no longer be added by accident.
- Creating a project whose name already exists (also archived ones; names are unique per workspace, case-insensitive) now says "Project name already exists" instead of the backend's bare "Bad Request" (`custom/project-save-error.ts`).

### 5. All projects in large workspaces (`custom: load every page of the project list`)

Merged upstream as `46c72809` ([CorrectRoadH/OpenTickly#178](https://github.com/CorrectRoadH/OpenTickly/pull/178)) after `v0.4.9`; this commit goes away at the first update to a tag that contains it (see [UPDATING.md](UPDATING.md#2-read-what-changed)).

The project list API returns at most 200 projects per page (151 by default), and upstream's frontend only asked for page 1. With more than 151 projects, the ones sorting last were missing everywhere (projects page, search, timer project picker, reports). `custom/fetch-all-pages.ts` fetches pages of 200 until a short page comes back; the shared `useProjectsQuery` uses it. Clients, tags and tasks are not affected for this workspace (clients are not paged; tags and tasks are far below 200).

### 6. Durations only (`custom: durations only, manual bar empties after adding`)

- The timer page shows no clock times. The manual bar has one date button and the duration field instead of start time, start date, arrow, stop time and stop date; the list rows show the duration without the `20:44 – 21:44` range. Entries still store start and stop (the API needs them) and the edit dialog still shows them. Switch: `SHOW_CLOCK_TIMES` in `custom/clock-times.ts`.
- With the times hidden, a typed duration ends **now** on the chosen date (today by default); pick another date to log time for an earlier day.
- As soon as an entry is added, the manual bar starts over, without waiting for the server: description, project, task, tags and billable are cleared and the duration is back at 0:00:00. If saving fails, a toast says so and description, project, task, tags and billable come back (unless a new entry was started in the meantime); the duration has to be typed again (`custom/ManualEntryComposer.tsx`).
- The manual bar's fields use theme colours. Upstream used white text and borders on focus and hover, which made the typed duration unreadable in the light theme.

### 7. Type to search projects (`custom: focus the project picker search field`)

Clicking the project icon on a list row or in the timer bar puts the cursor in the picker's search field, so you can type straight away. Focus leaving the picker (from the search field too) closes it; before, a picker whose search field had focus stayed open after clicking elsewhere. Other project pickers (edit dialog, bulk edit, timesheet) are unchanged: the focus is opt-in through `autoFocusSearch` on `ProjectPickerDropdown`.

### 8. Build and docs (`custom: image workflow and fork docs`)

`.github/workflows/custom-image.yml` builds the image on every push to `custom` and pushes it to GHCR, plus these docs.

## Upstream files touched

These are the possible merge conflict points when rebasing. Everything else is in new files.

| File | Change |
| --- | --- |
| `apps/website/src/features/tracking/ManualModeComposer.tsx` | Duration span replaced by `DurationInput`; `stopEdited` state; `handleDurationCommit`; `stopTime <= startTime` → `stopTime < startTime`; optional `showClockTimes` prop (default `true`) that swaps the time and date fields for one date button; `text-white`/`border-white` focus and hover classes replaced by theme variables |
| `apps/website/src/shared/ui/PickerDropdown.tsx` | Optional `autoFocus` on the `search` prop, passed to `PickerSearchField`'s `AppInput` |
| `apps/website/src/features/tracking/bulk-edit-pickers.tsx` | Optional `autoFocusSearch` prop on `ProjectPickerDropdown`, passed as `search.autoFocus` |
| `apps/website/src/features/tracking/list-view-inline-editors.tsx` | `ListRowProjectPicker`: `autoFocusSearch` and an `onBlur` on the dropdown wrapper that closes it when focus leaves |
| `apps/website/src/features/tracking/TimerBarProjectPicker.tsx` | Same two changes as the list row picker |
| `apps/website/src/features/tracking/ListEntryRow.tsx` | One import; the time range text is rendered only when `SHOW_CLOCK_TIMES` |
| `apps/website/src/shared/query/web-shell-projects.ts` | One import; `getProjects` wrapped in `fetchAllPages(...)` with `page`/`per_page` |
| `apps/website/src/pages/projects/ProjectEditorDialog.tsx` | Error toast uses `projectSaveErrorMessage(...)`; import swapped |
| `apps/website/src/features/tracking/EditorTimeRow.tsx` | Duration span replaced by `DurationInput` for stopped entries; `applyEditedDuration` |
| `apps/website/src/pages/mobile/MobileTimeEntryEditor.tsx` | Duration span replaced by `DurationInput` for stopped entries |
| `apps/website/src/shared/lib/shell-navigation.ts` | One import; the returned list is wrapped in `withoutHiddenNavItems(...)` |
| `apps/website/src/features/tracking/TimerComposerBar.tsx` | Imports; `<TimerInputModeToggle />` at the start of the right-hand button group; `ManualModeComposer` replaced by `ManualEntryComposer`, whose callback returns the create promise instead of `void` |
| `apps/website/src/features/tracking/store/timer-view-store.ts` | One import; `view` passes through `forkTimerView(...)` in the initial state, the stored value and `setView` |
| `apps/website/src/pages/shell/WorkspaceTimerPage.tsx` | `ViewTabGroup`/`ViewTab` block replaced by `<ForkViewTabs ... />`; imports adjusted |

New files: `features/tracking/duration-input.ts`, `features/tracking/DurationInput.tsx`, `custom/hidden-nav.ts`, `custom/timer-view.ts`, `custom/ForkViewTabs.tsx`, `custom/TimerInputModeToggle.tsx`, `custom/project-save-error.ts`, `custom/fetch-all-pages.ts`, `custom/clock-times.ts`, `custom/ManualEntryComposer.tsx`, their tests (`*.duration.test.tsx`, `features/tracking/DurationInput.test.tsx`, `duration-input.test.ts`, `hidden-nav.test.ts`, `custom/timer-view.test.tsx`, `custom/project-save-error.test.ts`, `custom/fetch-all-pages.test.ts`, `custom/ManualEntryComposer.test.tsx`, `custom/project-picker-focus.test.tsx`), `e2e/custom-typed-duration.spec.ts`, `e2e/custom-project-name-taken.spec.ts`, `e2e/custom-many-projects.spec.ts`, `e2e/custom-project-picker-focus.spec.ts`, `.github/workflows/custom-image.yml`, `docs/fork/*`.

No upstream test file was changed. Because the calendar view is gone, upstream e2e specs that use it fail on this branch (for example most of `e2e/time-entry-editor.spec.ts`, `VAL-CROSS-001/002` in `e2e/app-shell.spec.ts`, and specs that click the "List" view radio such as `e2e/list-row-project-and-favorite.spec.ts`); that is expected. The fork's CI runs only `check` and the unit tests.

## Decisions taken (confirmed by Davey, 7 Dec 2026)

1. A bare number means minutes (`25` = 25 minutes). `1:25` is h:mm. Seconds are not needed in practice, but `45s` and `0:10:00` are accepted.
2. In the manual bar a typed duration ends the entry at the stop time and moves the start back. If the stop time was never touched, the entry ends now (the bar's stop time is otherwise frozen at the moment the bar was opened).
3. Hidden sidebar items: approvals, members, auditLog, subscription; goals, import and billableRates added on 8 Dec 2026 (import stays reachable at `/workspaces/<id>/import`).
4. Timer page: list view only; the manual/automatic toggle comes back (7 Dec 2026).
5. Base tag `v0.4.9`; the VPS ran `correctroad/opentickly:latest`, which had the same digest as `0.4.9` on 7 Dec 2026. Image built for `linux/amd64` (VPS is `x86_64`).
6. No clock times on the timer page, only durations; the manual bar empties after each added entry (8 Dec 2026).

## Repository setup

- Remotes: `origin` = `DaveyS/OpenTickly`, `upstream` = `CorrectRoadH/OpenTickly`.
- The local clone authenticates pushes with the `DaveyS` gh account through a repo-local credential helper (`git config --get-all credential.https://github.com.helper`), so the active gh account can stay `UlumaOnline`.
- GitHub Actions in the fork: only `Custom image` is enabled. All upstream workflows are disabled (they would otherwise try to release, deploy or run nightlies).
