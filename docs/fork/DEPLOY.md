# Deploying the custom image

Run these on the VPS. They assume the compose folder is `~/opentickly`; replace it if yours is elsewhere.

Image: `ghcr.io/daveys/opentickly:custom`. Every build is also tagged `custom-<short-sha>`.

## 1. Check the running version

```bash
cd ~/opentickly && docker inspect --format '{{ index .Config.Labels "org.opencontainers.image.version" }}' $(docker compose ps -q opentoggl)
```

Upstream images show `v0.4.9`; custom images show `v0.4.9-custom.<sha>`.

**Version rule:** never deploy a custom image built on an older upstream tag than the one that last ran against this database. Migrations only go forward.

## 2. Back up the database

```bash
cd ~/opentickly && docker compose exec -T postgres pg_dump -U postgres opentoggl | gzip > backup-before-custom-$(date +%F).sql.gz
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
cd ~/opentickly && docker compose pull opentoggl && docker compose up -d
```

## 5. Check

Open https://tickly.dssystems.nl and do one hard reload first: the app ships a service worker that can keep serving the old frontend.

- Log in.
- Switch the timer bar to manual mode, type a description, click the duration, type `10m`, press Enter. A 10-minute entry ending now should appear.
- The sidebar no longer shows Approvals, Members, Audit Log or Subscription.

## Rollback

Put the previous image line back in `docker-compose.yml` (for example `ghcr.io/daveys/opentickly:custom-<previous-sha>` or `correctroad/opentickly:<version>`) and run step 4 again. Respect the version rule above: roll back only to an image built on the same or a newer upstream tag. If a migration has to be undone, restore the backup from step 2.
