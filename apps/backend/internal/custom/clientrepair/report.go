package clientrepair

import (
	"fmt"
	"io"
	"strconv"
)

// WriteReport prints what the repair does (dry run) or did (--apply).
func WriteReport(w io.Writer, resolutions []Resolution, plan Plan) error {
	if len(resolutions) == 0 {
		if _, err := fmt.Fprintln(w, "No CSV-imported entries sit on a project of another client."); err != nil {
			return err
		}
	}
	for _, resolution := range resolutions {
		group := resolution.Group
		target := "new project"
		if resolution.TargetProjectID != 0 {
			target = fmt.Sprintf("project %d", resolution.TargetProjectID)
		}
		_, err := fmt.Fprintf(w,
			"workspace %d: %d entries of %s on project %d %q (%s) -> %s %q\n",
			group.WorkspaceID, group.Entries, clientLabel(group.EntryClientName),
			group.ProjectID, group.ProjectName, clientLabel(group.ProjectClientName),
			target, resolution.TargetName)
		if err != nil {
			return err
		}
		for _, task := range resolution.Tasks {
			if _, err := fmt.Fprintf(w, "    task %d %q: %s\n", task.TaskID, task.TaskName, taskActionLabel(task)); err != nil {
				return err
			}
		}
	}
	if plan.OtherSourceEntries > 0 {
		_, err := fmt.Fprintf(w,
			"Left alone: %d entries not made by the CSV import whose client differs from their project's.\n",
			plan.OtherSourceEntries)
		if err != nil {
			return err
		}
	}
	return nil
}

func taskActionLabel(task TaskAction) string {
	switch task.Kind {
	case TaskMove:
		return "moves along (only these entries use it)"
	case TaskReuse:
		return fmt.Sprintf("entries use task %d %q of the target", task.TargetTaskID, task.TargetName)
	default:
		if task.TargetTaskID != 0 {
			return fmt.Sprintf("copied as task %d %q (other entries still use the original)", task.TargetTaskID, task.TargetName)
		}
		return fmt.Sprintf("copied as %q (other entries still use the original)", task.TargetName)
	}
}

func clientLabel(name *string) string {
	if name == nil {
		return "no client"
	}
	return "client " + strconv.Quote(*name)
}
