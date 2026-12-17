// Package clientscope keeps same-named projects of different clients apart
// (fork-only, see docs/fork). The schema allows a project name and a task
// name only once per workspace, while Toggl allows "Algemeen" once per
// client. The first project keeps the plain name; a project of another client
// gets the client in its name: "Algemeen (Arx Groep)". Tasks follow the same
// rule with their project's client, then their project's name.
package clientscope

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// NoClientLabel names the missing client in a disambiguated project name.
const NoClientLabel = "no client"

type DB interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// ProjectNames lists the names a project of this client may carry, preferred first.
func ProjectNames(name string, clientName *string) []string {
	name = strings.TrimSpace(name)
	return []string{name, fmt.Sprintf("%s (%s)", name, clientLabel(clientName))}
}

// TaskNames lists the names a task of this project may carry, preferred first.
func TaskNames(name string, clientName *string, projectName string) []string {
	name = strings.TrimSpace(name)
	return []string{
		name,
		fmt.Sprintf("%s (%s)", name, clientLabel(clientName)),
		fmt.Sprintf("%s (%s)", name, strings.TrimSpace(projectName)),
	}
}

func clientLabel(clientName *string) string {
	if clientName == nil || strings.TrimSpace(*clientName) == "" {
		return NoClientLabel
	}
	return strings.TrimSpace(*clientName)
}

// FindProject returns the project of this client that carries one of the names.
func FindProject(ctx context.Context, db DB, workspaceID int64, clientID *int64, names []string) (int64, bool, error) {
	for _, name := range names {
		id, found, err := findOne(ctx, db, `
			select id from catalog_projects
			where workspace_id = $1 and client_id is not distinct from $2 and lower(name) = lower($3)
		`, workspaceID, clientID, name)
		if err != nil || found {
			return id, found, err
		}
	}
	return 0, false, nil
}

// FindTask returns the task of this project that carries one of the names.
func FindTask(ctx context.Context, db DB, workspaceID int64, projectID int64, names []string) (int64, bool, error) {
	for _, name := range names {
		id, found, err := findOne(ctx, db, `
			select id from catalog_tasks
			where workspace_id = $1 and project_id = $2 and lower(name) = lower($3)
		`, workspaceID, projectID, name)
		if err != nil || found {
			return id, found, err
		}
	}
	return 0, false, nil
}

// FreeProjectName returns the first name no project in the workspace uses yet.
func FreeProjectName(ctx context.Context, db DB, workspaceID int64, names []string) (string, error) {
	return freeName(ctx, db, "catalog_projects", workspaceID, 0, names)
}

// ProjectNameFor returns the name an existing project should carry: its
// current name when that is one of the names, else the first free one.
func ProjectNameFor(ctx context.Context, db DB, workspaceID int64, projectID int64, names []string) (string, error) {
	var current string
	err := db.QueryRow(ctx, `select name from catalog_projects where workspace_id = $1 and id = $2`,
		workspaceID, projectID).Scan(&current)
	if err != nil {
		return "", fmt.Errorf("lookup project %d: %w", projectID, err)
	}
	for _, name := range names {
		if strings.EqualFold(strings.TrimSpace(current), name) {
			return current, nil
		}
	}
	return freeName(ctx, db, "catalog_projects", workspaceID, projectID, names)
}

// FreeTaskName returns the first name no task in the workspace uses yet.
func FreeTaskName(ctx context.Context, db DB, workspaceID int64, names []string) (string, error) {
	return freeName(ctx, db, "catalog_tasks", workspaceID, 0, names)
}

func freeName(ctx context.Context, db DB, table string, workspaceID int64, exceptID int64, names []string) (string, error) {
	for _, name := range names {
		_, taken, err := findOne(ctx, db, fmt.Sprintf(
			`select id from %s where workspace_id = $1 and lower(name) = lower($2) and id <> $3`, table,
		), workspaceID, name, exceptID)
		if err != nil {
			return "", err
		}
		if !taken {
			return name, nil
		}
	}
	return "", fmt.Errorf("every name for %q is taken in %s: %q", names[0], table, names)
}

// ClientName looks up a client's name; nil for no client.
func ClientName(ctx context.Context, db DB, clientID *int64) (*string, error) {
	if clientID == nil {
		return nil, nil
	}
	var name string
	if err := db.QueryRow(ctx, `select name from catalog_clients where id = $1`, *clientID).Scan(&name); err != nil {
		return nil, fmt.Errorf("lookup client %d: %w", *clientID, err)
	}
	return &name, nil
}

func findOne(ctx context.Context, db DB, sql string, args ...any) (int64, bool, error) {
	var id int64
	err := db.QueryRow(ctx, sql+" order by id limit 1", args...).Scan(&id)
	switch {
	case err == nil:
		return id, true, nil
	case errors.Is(err, pgx.ErrNoRows):
		return 0, false, nil
	default:
		return 0, false, fmt.Errorf("lookup by name: %w", err)
	}
}
