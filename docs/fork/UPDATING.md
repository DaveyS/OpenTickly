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

Also read the release notes on GitHub (`gh release view NEW_TAG -R CorrectRoadH/OpenTickly`): they list upgrade notes such as new migrations or settings.

If upstream now ships something a fork commit does (a way to hide sidebar items, its own manual mode toggle, list-only timer page), drop our commit for it instead of resolving conflicts. Check with the fork's own tests: put the fork test back on top of the new tag and run it against upstream's code; if it passes, upstream covers it.

Migrations only go forward. Check which ones the new tag adds (`git diff --stat OLD_TAG NEW_TAG -- apps/backend/internal/platform/migrate/migrations`) and mention them before deploying: after the deploy, the previous image can no longer run against this database without restoring the backup.

## 3. Rebase our commits onto the new tag

```bash
cd ~/Development/OpenTickly && git branch custom-OLD_TAG-backup custom && git switch custom && git rebase --onto NEW_TAG OLD_TAG custom
```

With many upstream changes it is easier to build a fresh branch: `git switch -c custom-NEW_TAG NEW_TAG`, `git cherry-pick` the `custom:` commits one by one (skip the deploy-log commits and the dropped ones, and take the latest docs and deploy log from the backup branch), then point `custom` at it with `git branch -f custom custom-NEW_TAG`. That is how the moves to `v0.8.0` and `v0.10.0` were done.

On a conflict, the fix is almost always "re-apply our few lines to the new upstream version of the file". The touched upstream files and what changed in each are listed in [README.md](README.md#upstream-files-touched). Never keep an old copy of an upstream file.

## 4. Verify

```bash
cd ~/Development/OpenTickly && vp install --frozen-lockfile && vp run check && vp run test:unit
```

With the local backend (`air`) and frontend (`vp run website#dev`) running, also run the fork's e2e spec:

```bash
cd ~/Development/OpenTickly && vp run test:e2e:website e2e/custom-typed-duration.spec.ts e2e/custom-project-name-taken.spec.ts e2e/project-duration-display.spec.ts
```

Upstream renames test ids now and then (for example `time-entry-editor-duration` became `time-entry-editor-duration-input`); fix the fork spec, not the app. Upstream specs that use the calendar view fail on this branch by design (see [README.md](README.md#upstream-files-touched)); do not "fix" them.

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
