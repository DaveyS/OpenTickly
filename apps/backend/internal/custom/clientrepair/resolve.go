package clientrepair

import (
	"context"
	"fmt"

	"opentoggl/backend/apps/backend/internal/custom/clientscope"
)

type TaskActionKind string

const (
	// TaskMove moves the task itself: only the moved entries use it.
	TaskMove TaskActionKind = "move"
	// TaskReuse points the entries at a task the target project already has.
	TaskReuse TaskActionKind = "reuse"
	// TaskCopy creates a copy under the target: other entries still use the task.
	TaskCopy TaskActionKind = "copy"
)

type TaskAction struct {
	TaskID   int64
	TaskName string
	Kind     TaskActionKind
	// TargetTaskID is set for TaskReuse.
	TargetTaskID int64
	// TargetName is the task's name under the target project.
	TargetName string
}

// Resolution says where one group's entries go.
type Resolution struct {
	Group Group
	// TargetProjectID is 0 when the target project has to be created.
	TargetProjectID int64
	TargetName      string
	Tasks           []TaskAction
}

// resolve decides the target for a group without changing anything.
func resolve(ctx context.Context, db querier, group Group) (Resolution, error) {
	resolution := Resolution{Group: group}
	names := clientscope.ProjectNames(group.ProjectName, group.EntryClientName)
	targetID, found, err := clientscope.FindProject(ctx, db, group.WorkspaceID, group.EntryClientID, names)
	if err != nil {
		return Resolution{}, err
	}
	if found {
		resolution.TargetProjectID = targetID
		if err := db.QueryRow(ctx, `select name from catalog_projects where id = $1`, targetID).
			Scan(&resolution.TargetName); err != nil {
			return Resolution{}, fmt.Errorf("lookup project %d: %w", targetID, err)
		}
	} else {
		resolution.TargetName, err = clientscope.FreeProjectName(ctx, db, group.WorkspaceID, names)
		if err != nil {
			return Resolution{}, err
		}
	}

	for _, taskID := range group.TaskIDs {
		action, err := resolveTask(ctx, db, resolution, taskID)
		if err != nil {
			return Resolution{}, err
		}
		resolution.Tasks = append(resolution.Tasks, action)
	}
	return resolution, nil
}

func resolveTask(ctx context.Context, db querier, resolution Resolution, taskID int64) (TaskAction, error) {
	group := resolution.Group
	action := TaskAction{TaskID: taskID}
	if err := db.QueryRow(ctx, `select name from catalog_tasks where id = $1`, taskID).Scan(&action.TaskName); err != nil {
		return TaskAction{}, fmt.Errorf("lookup task %d: %w", taskID, err)
	}
	names := clientscope.TaskNames(action.TaskName, group.EntryClientName, resolution.TargetName)

	if resolution.TargetProjectID != 0 {
		existingID, found, err := clientscope.FindTask(ctx, db, group.WorkspaceID, resolution.TargetProjectID, names)
		if err != nil {
			return TaskAction{}, err
		}
		if found {
			action.Kind, action.TargetTaskID = TaskReuse, existingID
			err := db.QueryRow(ctx, `select name from catalog_tasks where id = $1`, existingID).Scan(&action.TargetName)
			return action, err
		}
	}

	var otherUses int
	err := db.QueryRow(ctx, `
		select count(*)::int from tracking_time_entries
		where task_id = $1
			and not (project_id = $2 and client_id is not distinct from $3 and created_with = $4)
	`, taskID, group.ProjectID, group.EntryClientID, CSVImportSource).Scan(&otherUses)
	if err != nil {
		return TaskAction{}, fmt.Errorf("count uses of task %d: %w", taskID, err)
	}
	if otherUses == 0 {
		action.Kind, action.TargetName = TaskMove, action.TaskName
		return action, nil
	}
	action.Kind = TaskCopy
	action.TargetName, err = clientscope.FreeTaskName(ctx, db, group.WorkspaceID, names)
	return action, err
}
