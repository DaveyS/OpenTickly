# Repair: imported entries on another client's project

> History only. The repair ran on 18 Dec 2026. Since the move to `v0.10.0` the fork no longer has the `repair-client-projects` command (it is on branch `custom-v0.8.0-backup`), and upstream allows the same project name per client, so the "(client)" names below were renamed back on 21 Dec 2026.

One-off repair for data that the Toggl CSV import damaged before `custom: keep same-named projects of different clients apart`. Run it once, on the VPS, after deploying an image that contains that commit.

## What went wrong

Toggl allows one project called "Algemeen" per client. OpenTickly allows a project name (and a task name) only once per workspace (`catalog_projects_workspace_name_key`, `catalog_tasks_workspace_name_key`). The CSV import looked projects up by name only, so Arx Groep's "Algemeen" entries were filed under Happy Kids' "Algemeen" (project `169678735`), with no error. The entries kept their own client (`tracking_time_entries.client_id` = Arx Groep), which is why reports showed "Algemeen · Arx Groep" on a Happy Kids project. Arx Groep's own "Algemeen" was never created. Tasks had the same problem: a task name was matched within the merged project, so both clients' entries share one "Overleg" task.

Since that commit the import gives a same-named project of another client the client in its name, for example "Algemeen (Arx Groep)", and tasks follow the same rule. See section 9 of [README.md](README.md).

## What the repair does

`opentoggl repair-client-projects` looks for entries made by the CSV import (`created_with = 'time_entries_csv'`) whose client differs from their project's client. Per project and client it:

1. Finds the client's own project: a project of that client called "Algemeen" or "Algemeen (Arx Groep)". A project you already made by hand is reused. Otherwise it creates "Algemeen (Arx Groep)" with the source project's colour, billable and private settings and members.
2. Handles the tasks those entries use. A task that only these entries use moves along to the new project. A task the target already has (same name, or with " (Arx Groep)") is reused. A task that other entries still use (for example Happy Kids' entries on "Overleg") gets a copy under the new project, named "Overleg (Arx Groep)".
3. Moves the entries to that project and task.

It never touches entries that the app or the API made. Those can legitimately differ: when you change a project's client by hand, the app leaves the client of the existing entries as it was. The dry run counts them under "Left alone".

Without `--apply` it changes nothing. With `--apply` everything happens in one transaction: either all of it or none of it.

## Running it

On the VPS (`ssh dssystems`). The container already has `DATABASE_URL`.

### 1. Back up the database

```bash
cd /opt/opentickly && docker compose exec -T postgres pg_dump -U postgres opentoggl | gzip > backup-before-client-repair-$(date +%F-%H%M).sql.gz
```

### 2. Dry run

```bash
cd /opt/opentickly && docker compose exec opentoggl opentoggl repair-client-projects
```

Expected output, now that "Algemeen (Arx Groep)" already exists under Arx Groep (ids and counts are examples):

```text
Dry run: nothing is changed. Run again with --apply to move these entries.
workspace 1: 42 entries of client "Arx Groep" on project 169678735 "Algemeen" (client "Happy Kids") -> project 169678801 "Algemeen (Arx Groep)"
    task 5012 "Overleg": copied as "Overleg (Arx Groep)" (other entries still use the original)
    task 5013 "Support": moves along (only these entries use it)
```

Check per line:

- The entry client and the target are right: Arx Groep's entries go to Arx Groep's project.
- `-> project <id>` means an existing project is reused; `-> new project` means it will be created. If it says `new project` while you already made "Algemeen (Arx Groep)", that project is not under the client Arx Groep: fix its client in the app first and run the dry run again.
- A `Left alone: N entries` line lists entries the repair will not move. Look at those by hand if N is not 0.

### 3. Apply

```bash
cd /opt/opentickly && docker compose exec opentoggl opentoggl repair-client-projects --apply
```

It prints the same lines under `Applied:`, with the ids of created tasks. Run the dry run once more afterwards: it should say `No CSV-imported entries sit on a project of another client.`

### 4. Check

- In the app, Projects: "Algemeen" (Happy Kids) and "Algemeen (Arx Groep)" (Arx Groep).
- A report filtered on Arx Groep shows its hours on "Algemeen (Arx Groep)", and none on Happy Kids' "Algemeen".
- Through the MCP: `list_projects` returns both projects.

To undo, restore the backup from step 1.
