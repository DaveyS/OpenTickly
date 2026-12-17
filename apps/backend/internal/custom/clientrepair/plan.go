// Package clientrepair repairs time entries that the Toggl CSV import filed
// under a same-named project of another client (fork-only, see docs/fork).
package clientrepair

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// CSVImportSource is the created_with value of entries made by the CSV import.
const CSVImportSource = "time_entries_csv"

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Group is one set of CSV-imported entries whose client differs from the
// client of the project they sit on.
type Group struct {
	WorkspaceID       int64
	ProjectID         int64
	ProjectName       string
	ProjectClientID   *int64
	ProjectClientName *string
	EntryClientID     *int64
	EntryClientName   *string
	Entries           int
	TaskIDs           []int64
}

// Plan is what the repair would do, read without changing anything.
type Plan struct {
	Groups []Group
	// OtherSourceEntries counts mismatched entries not made by the CSV import.
	// The repair leaves them alone: the app keeps an entry's client when a
	// project's client is changed later, so those can be legitimate.
	OtherSourceEntries int
}

func BuildPlan(ctx context.Context, db querier) (Plan, error) {
	rows, err := db.Query(ctx, `
		select e.workspace_id, p.id, p.name, p.client_id, pc.name, e.client_id, ec.name,
			count(*)::int,
			coalesce(array_agg(distinct e.task_id) filter (where e.task_id is not null), '{}')
		from tracking_time_entries e
		join catalog_projects p on p.id = e.project_id
		left join catalog_clients pc on pc.id = p.client_id
		left join catalog_clients ec on ec.id = e.client_id
		where e.client_id is distinct from p.client_id and e.created_with = $1
		group by e.workspace_id, p.id, p.name, p.client_id, pc.name, e.client_id, ec.name
		order by e.workspace_id, lower(p.name), p.id, ec.name nulls first
	`, CSVImportSource)
	if err != nil {
		return Plan{}, fmt.Errorf("list mismatched entries: %w", err)
	}
	groups, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Group, error) {
		var group Group
		err := row.Scan(&group.WorkspaceID, &group.ProjectID, &group.ProjectName,
			&group.ProjectClientID, &group.ProjectClientName,
			&group.EntryClientID, &group.EntryClientName, &group.Entries, &group.TaskIDs)
		return group, err
	})
	if err != nil {
		return Plan{}, fmt.Errorf("scan mismatched entries: %w", err)
	}

	plan := Plan{Groups: groups}
	err = db.QueryRow(ctx, `
		select count(*)::int
		from tracking_time_entries e
		join catalog_projects p on p.id = e.project_id
		where e.client_id is distinct from p.client_id and e.created_with <> $1
	`, CSVImportSource).Scan(&plan.OtherSourceEntries)
	if err != nil {
		return Plan{}, fmt.Errorf("count other mismatched entries: %w", err)
	}
	return plan, nil
}
