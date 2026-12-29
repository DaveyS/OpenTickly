# Deploying the custom image

Run these on the VPS (`ssh dssystems`). The compose folder is `/opt/opentickly` (compose project `opentoggl-self-hosted`, container `opentickly`). Other projects on the server (`/opt/opengym`, `/opt/caddy`) must not be touched.

Image: `ghcr.io/daveys/opentickly:custom`. Every build is also tagged `custom-<short-sha>`.

## 1. Check the running version

```bash
cd /opt/opentickly && docker inspect --format '{{ index .Config.Labels "org.opencontainers.image.version" }}' opentickly
```

Upstream images show the tag (`v0.10.0`); custom images show `<tag>-custom.<sha>`.

**Version rule:** never deploy a custom image built on an older upstream tag than the one that last ran against this database. Migrations only go forward.

## 2. Back up the database

```bash
cd /opt/opentickly && docker compose exec -T postgres pg_dump -U postgres opentoggl | gzip > backup-before-custom-$(date +%F-%H%M).sql.gz
```

## 3. Point compose at the custom image (first time only)

In `docker-compose.yml`, change

```yaml
    image: correctroad/opentickly:latest
```

to

```yaml
    image: ghcr.io/daveys/opentickly:custom
```

If the GHCR package is still private, the pull needs a login first (`docker login ghcr.io` with a token that has `read:packages`). Setting the package to public avoids that; the image contains no secrets.

## 4. Deploy

```bash
cd /opt/opentickly && docker compose pull opentoggl && docker compose up -d
```

## 5. Check

Open https://tickly.dssystems.nl and do one hard reload first: the app ships a service worker that can keep serving the old frontend.

- Log in.
- The timer page shows only the list (no Calendar/List/Timesheet switcher).
- Click the manual mode button left of the play button, type a description, click the duration (it empties), type `10m`, press Enter. A 10-minute entry ending now should appear, and the bar should be empty again (0:00:00) right after Enter. In the light theme the duration stays readable while typing.
- No clock times in the bar or the list rows, only a date and durations.
- Click the project icon on an entry and type right away: the picker's search field already has the cursor.
- The sidebar no longer shows Approvals, Members, Audit Log, Subscription, Goals, Import or Billable rates.

## MCP for Claude (since v0.8.0)

The instance serves an MCP endpoint at `https://tickly.dssystems.nl/mcp` (upstream feature since `v0.6.0`, see `docs/mcp/README.md`). OAuth sign-in for clients such as claude.ai only works once the **Site URL** is set to `https://tickly.dssystems.nl` in Instance admin → Settings; without it the discovery endpoints return 503 and `/mcp` takes API tokens only. Changing the Site URL later invalidates every connected app.

Check from outside:

```bash
curl -s -o /dev/null -w '%{http_code}\n' https://tickly.dssystems.nl/.well-known/oauth-protected-resource/mcp
```

200 means OAuth is ready; 503 means the Site URL is missing. Connected apps can be revoked under Profile → Connected apps.

## Rollback

Put the previous image line back in `docker-compose.yml` (for example `ghcr.io/daveys/opentickly:custom-<previous-sha>` or `correctroad/opentickly:<version>`) and run step 4 again. Respect the version rule above: roll back only to an image built on the same or a newer upstream tag. If a migration has to be undone, restore the backup from step 2.

## Deploy log

- 2026-12-07: first deploy. Upgraded from upstream `0.4.8` to `v0.4.9-custom.cd4575af` (migration 19 → 20). Backup: `/opt/opentickly/backup-before-custom-2026-12-07.sql.gz`; previous compose file: `/opt/opentickly/docker-compose.yml.bak`.
- 2026-12-08: `v0.4.9-custom.cd4575af` → `v0.4.9-custom.4a80d938` (manual mode toggle, list-only timer page; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-08-0002.sql.gz`.
- 2026-12-08: `v0.4.9-custom.4a80d938` → `v0.4.9-custom.78472c0c` (manual bar opens at 0:00:00, clear message for duplicate project names; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-08-0141.sql.gz`.
- 2026-12-08: `v0.4.9-custom.78472c0c` → `v0.4.9-custom.16d480b4` (all projects load in workspaces with more than 151 projects; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-08-0154.sql.gz`.
- 2026-12-08: `v0.4.9-custom.16d480b4` → `v0.4.9-custom.b4eaf9b1` (durations only, manual bar empties after adding, Goals and Import hidden; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-08-0457.sql.gz`.
- 2026-12-08: `v0.4.9-custom.b4eaf9b1` → `v0.4.9-custom.0bdd529b` (project picker search field gets the cursor; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-08-0521.sql.gz`.
- 2026-12-08: `v0.4.9-custom.0bdd529b` → `v0.4.9-custom.898f435d` (manual bar empties right away, readable duration in the light theme, Billable rates hidden; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-08-1813.sql.gz`.
- 2026-12-10: `v0.4.9-custom.898f435d` → `v0.4.9-custom.c1a4b9a5` (clicking a duration field empties it; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-10-2107.sql.gz`.
- 2026-12-17: `v0.4.9-custom.c1a4b9a5` → `v0.8.0-custom.af7e7a6d` (fork rebuilt on upstream v0.8.0: upstream typed durations, MCP endpoint, 2FA, SSO, mobile redesign; migrations 20 → 23). Backup: `/opt/opentickly/backup-before-custom-2026-12-17-2333.sql.gz`. Rolling back to a v0.4.9 image needs that backup restored.
- 2026-12-17: `v0.8.0-custom.af7e7a6d` → `v0.8.0-custom.c54cce75` (service worker lets the MCP OAuth endpoints through, so Claude can sign in; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-17-2344.sql.gz`. Close every OpenTickly tab once so the new service worker takes over.
- 2026-12-17: `v0.8.0-custom.c54cce75` → `v0.8.0-custom.70606878` (OAuth server accepts claude.ai as client; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-17-2359.sql.gz`.
- 2026-12-18: `v0.8.0-custom.0d6e3942` → `v0.8.0-custom.e592130a` (import keeps same-named projects of different clients apart, `repair-client-projects` command; no migration). Backup: `/opt/opentickly/backup-before-client-repair-2026-12-18-0734.sql.gz`. Before the repair, the client of 58 CSV-imported entries without a client on "Uitblinkers.ai" (project 157272973) was set by hand to that project's client, Uluma B.V. `repair-client-projects --apply` then moved 329 entries in 15 groups: Arx Groep's 154 to the existing "Algemeen (Arx Groep)" (222746929), the rest to 14 new projects (222746930–222746943). A dry run afterwards found nothing left.
- 2026-12-21: `v0.8.0-custom.e592130a` → `v0.10.0-custom.0c64e7a7` (fork rebuilt on upstream v0.10.0: iCal feed, project member rates, passkeys, billable rate units fixed; our merged PRs #197 and #198 replace three fork commits; migrations 23 → 27). Backup: `/opt/opentickly/backup-before-custom-2026-12-21-1836.sql.gz`. Afterwards the 15 projects the fork had renamed (222746929–222746943, for example "Algemeen (Arx Groep)") got their plain names back with one SQL update; no tasks had a client suffix. Rolling back to a v0.8.0 image needs that backup restored.
- 2026-12-22: `v0.10.0-custom.0c64e7a7` → `v0.10.0-custom.f4bb2c2c` (full project and client names in the timer list; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-22-0611.sql.gz`.
- 2026-12-29: `v0.10.0-custom.f4bb2c2c` → `v0.10.1-custom.5a4eeaae` (fork rebased on upstream v0.10.1: report summary keeps same-named projects apart and uses project colours, collapsible desktop sidebar; no migration). Backup: `/opt/opentickly/backup-before-custom-2026-12-29-2326.sql.gz`.
