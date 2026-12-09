# Updating the fork to a new upstream release

Ask Claude Code to run this routine when you want an update. Work in the local clone (`~/Development/OpenTickly`).

`OLD_TAG` is the tag `custom` is based on now (see `git describe --tags --abbrev=0 --match 'v*' --exclude '*-nightly*' custom`). `NEW_TAG` is the newest stable upstream tag. Never use a nightly tag (`v*-nightly.N`) and never upstream `main`.

## 1. Find the new tag

```bash
cd ~/Development/OpenTickly && git fetch upstream --tags && git tag --list 'v*' --sort=-v:refname | grep -v nightly | head -3
```

## 2. Read what changed

Read upstream's `CHANGELOG.md` between the two tags:

```bash
cd ~/Development/OpenTickly && git diff OLD_TAG NEW_TAG -- CHANGELOG.md
```

Typed durations: [CorrectRoadH/OpenTickly#177](https://github.com/CorrectRoadH/OpenTickly/pull/177) was closed as superseded by upstream's own version ([#179](https://github.com/CorrectRoadH/OpenTickly/pull/179), merge `299735e1`, 9 Dec 2026). Once `NEW_TAG` contains `299735e1`, replace `custom: typed duration input in manual composer and editor` with upstream's `DurationInput`/`parseDurationInput` (rules in upstream `docs/issue-fixes/duration-entry.md`). Check the differences with the decisions in [README.md](README.md#decisions-taken-confirmed-by-davey-7-dec-2026) first: upstream reads a bare decimal (`1.2`) as hours and caps at 999h; check that Dutch units (`1u`, `uur`) and the fork's manual-bar behaviour (date only, ends now, empties right away) survive, and keep a small fork commit only for what upstream lacks.

Our project-list fix was merged upstream as `46c72809` ([CorrectRoadH/OpenTickly#178](https://github.com/CorrectRoadH/OpenTickly/pull/178), 9 Dec 2026). Once `git merge-base --is-ancestor 46c72809 NEW_TAG` succeeds, drop `custom: load every page of the project list` and point its one import in `web-shell-projects.ts` back to upstream's `shared/query/fetch-all-pages.ts` (same code); then delete `custom/fetch-all-pages.ts`, its test and `e2e/custom-many-projects.spec.ts` (upstream has `e2e/projects-many-pages.spec.ts`).

If upstream now ships typed durations, a way to hide sidebar items or its own manual mode toggle, drop our commit for it (`git rebase -i` is not available to Claude Code, so use `git rebase --onto` around that commit, or revert it) instead of resolving conflicts.

## 3. Rebase our commits onto the new tag

```bash
cd ~/Development/OpenTickly && git switch custom && git rebase --onto NEW_TAG OLD_TAG custom
```

On a conflict, the fix is almost always "re-apply our few lines to the new upstream version of the file". The touched upstream files and what changed in each are listed in [README.md](README.md#upstream-files-touched). Never keep an old copy of an upstream file.

## 4. Verify

```bash
cd ~/Development/OpenTickly && vp install --frozen-lockfile && vp run check && vp run test:unit
```

With the local backend (`air`) and frontend (`vp run website#dev`) running, also run the fork's e2e spec:

```bash
cd ~/Development/OpenTickly && vp run test:e2e:website e2e/custom-typed-duration.spec.ts e2e/custom-project-name-taken.spec.ts e2e/custom-many-projects.spec.ts e2e/custom-project-picker-focus.spec.ts
```

Upstream specs that use the calendar view fail on this branch by design (see [README.md](README.md#upstream-files-touched)); do not "fix" them.

## 5. Push

Push the new base tag first, so the image workflow can name the version, then the branch:

```bash
cd ~/Development/OpenTickly && git push origin NEW_TAG
```

```bash
cd ~/Development/OpenTickly && git push --force-with-lease origin custom
```

The push builds a new image (`Custom image` workflow in the fork's Actions tab), labelled `NEW_TAG-custom.<short-sha>`.

## 6. Deploy

Repeat [DEPLOY.md](DEPLOY.md) steps 2, 4 and 5 on the VPS.
