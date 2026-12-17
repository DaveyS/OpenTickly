package clientrepair

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Preview resolves every group without changing anything (the dry run).
func Preview(ctx context.Context, db querier) ([]Resolution, Plan, error) {
	plan, err := BuildPlan(ctx, db)
	if err != nil {
		return nil, Plan{}, err
	}
	resolutions := make([]Resolution, 0, len(plan.Groups))
	for _, group := range plan.Groups {
		resolution, err := resolve(ctx, db, group)
		if err != nil {
			return nil, Plan{}, err
		}
		resolutions = append(resolutions, resolution)
	}
	return resolutions, plan, nil
}

// Apply moves every group in one transaction. Each group is resolved right
// before it moves, so a project created for one group is reused by the next.
func Apply(ctx context.Context, pool *pgxpool.Pool) ([]Resolution, Plan, error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, Plan{}, fmt.Errorf("begin repair: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	plan, err := BuildPlan(ctx, tx)
	if err != nil {
		return nil, Plan{}, err
	}
	resolutions := make([]Resolution, 0, len(plan.Groups))
	for _, group := range plan.Groups {
		resolution, err := resolve(ctx, tx, group)
		if err != nil {
			return nil, Plan{}, err
		}
		if resolution.TargetProjectID, err = ensureTargetProject(ctx, tx, resolution); err != nil {
			return nil, Plan{}, err
		}
		if err := moveGroup(ctx, tx, &resolution); err != nil {
			return nil, Plan{}, err
		}
		resolutions = append(resolutions, resolution)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, Plan{}, fmt.Errorf("commit repair: %w", err)
	}
	return resolutions, plan, nil
}

// ensureTargetProject creates the target as a copy of the source project's
// settings and members, under the entries' client.
func ensureTargetProject(ctx context.Context, tx pgx.Tx, resolution Resolution) (int64, error) {
	if resolution.TargetProjectID != 0 {
		return resolution.TargetProjectID, nil
	}
	group := resolution.Group
	var projectID int64
	err := tx.QueryRow(ctx, `
		insert into catalog_projects (workspace_id, client_id, name, active, pinned, color, billable, is_private, created_by)
		select workspace_id, $2, $3, active, pinned, color, billable, is_private, created_by
		from catalog_projects where id = $1
		returning id
	`, group.ProjectID, group.EntryClientID, resolution.TargetName).Scan(&projectID)
	if err != nil {
		return 0, fmt.Errorf("create project %q: %w", resolution.TargetName, err)
	}
	_, err = tx.Exec(ctx, `
		insert into catalog_project_users (project_id, user_id, role)
		select $2, user_id, role from catalog_project_users where project_id = $1
		on conflict (project_id, user_id) do nothing
	`, group.ProjectID, projectID)
	if err != nil {
		return 0, fmt.Errorf("copy members to project %q: %w", resolution.TargetName, err)
	}
	return projectID, nil
}

func moveGroup(ctx context.Context, tx pgx.Tx, resolution *Resolution) error {
	group := resolution.Group
	const inGroup = `project_id = $1 and client_id is not distinct from $2 and created_with = $3`
	for i := range resolution.Tasks {
		action := &resolution.Tasks[i]
		switch action.Kind {
		case TaskMove:
			if _, err := tx.Exec(ctx, `update catalog_tasks set project_id = $2 where id = $1`,
				action.TaskID, resolution.TargetProjectID); err != nil {
				return fmt.Errorf("move task %d: %w", action.TaskID, err)
			}
			continue
		case TaskCopy:
			err := tx.QueryRow(ctx, `
				insert into catalog_tasks (workspace_id, project_id, name, active, created_by)
				select workspace_id, $2, $3, active, created_by from catalog_tasks where id = $1
				returning id
			`, action.TaskID, resolution.TargetProjectID, action.TargetName).Scan(&action.TargetTaskID)
			if err != nil {
				return fmt.Errorf("copy task %d as %q: %w", action.TaskID, action.TargetName, err)
			}
		case TaskReuse:
		}
		if _, err := tx.Exec(ctx, `update tracking_time_entries set task_id = $4, updated_at = now()
			where `+inGroup+` and task_id = $5`,
			group.ProjectID, group.EntryClientID, CSVImportSource, action.TargetTaskID, action.TaskID); err != nil {
			return fmt.Errorf("point entries at task %d: %w", action.TargetTaskID, err)
		}
	}
	if _, err := tx.Exec(ctx, `update tracking_time_entries set project_id = $4, updated_at = now() where `+inGroup,
		group.ProjectID, group.EntryClientID, CSVImportSource, resolution.TargetProjectID); err != nil {
		return fmt.Errorf("move entries to project %d: %w", resolution.TargetProjectID, err)
	}
	return nil
}
