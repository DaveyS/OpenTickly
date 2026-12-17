package postgres

import (
	"log/slog"
	"testing"

	app "opentoggl/backend/apps/backend/internal/importing/application"
	"opentoggl/backend/apps/backend/internal/log"
	"opentoggl/backend/apps/backend/internal/testsupport/pgtest"
)

// Two clients each have a project called "Algemeen" in Toggl. The CSV import
// must keep them apart instead of filing both clients' entries under one project.
const sameProjectNameTwoClientsCSV = `"User","Email","Client","Project","Task","Description","Billable","Start date","Start time","End date","End time","Duration","Tags"
"Davey","self@example.com","Happy Kids","Algemeen","Overleg","hk 1","No","2026-11-02","09:00:00","2026-11-02","10:00:00","01:00:00",""
"Davey","self@example.com","Arx Groep","Algemeen","Overleg","arx 1","No","2026-11-02","10:00:00","2026-11-02","11:00:00","01:00:00",""
"Davey","self@example.com","Arx Groep","Algemeen","","arx 2","No","2026-11-03","10:00:00","2026-11-03","11:00:00","01:00:00",""
"Davey","self@example.com","","Algemeen","","no client","No","2026-11-04","10:00:00","2026-11-04","11:00:00","01:00:00",""
`

func clientScopedImportFixture(t *testing.T) (*Store, *app.Service) {
	t.Helper()
	db := pgtest.OpenEphemeral(t)
	_, err := db.Pool.Exec(t.Context(), `
		insert into tenant_organizations(name) values ('Org');
		insert into tenant_workspaces(organization_id,name) values (1,'Target');
		insert into identity_users(email,full_name,password_hash,api_token,state,product_emails_disable_code,weekly_report_disable_code)
		values ('self@example.com','Davey','hash','token','active','product','weekly');
		insert into membership_workspace_members(workspace_id,user_id,email,role,state)
		values (1,1,'self@example.com','admin','joined');
	`)
	if err != nil {
		t.Fatal(err)
	}
	store := NewStore(db.Pool)
	service, err := app.NewService(store, log.NewZapLogger(slog.Default()))
	if err != nil {
		t.Fatal(err)
	}
	return store, service
}

func importCSV(t *testing.T, service *app.Service, content string) {
	t.Helper()
	job, err := service.StartWorkspaceTimeEntriesImport(t.Context(), 1, 1, app.ImportSourceTimeEntriesCSV, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != app.ImportStatusCompleted {
		t.Fatalf("import job status = %q, error = %q", job.Status, job.ErrorMessage)
	}
}

func TestCSVImportKeepsSameNamedProjectsOfDifferentClientsApart(t *testing.T) {
	store, service := clientScopedImportFixture(t)
	importCSV(t, service, sameProjectNameTwoClientsCSV)

	var entries, projectMismatches, taskMismatches, projects int
	err := store.pool.QueryRow(t.Context(), `
		select
			(select count(*) from tracking_time_entries),
			(select count(*) from tracking_time_entries e
				join catalog_projects p on p.id = e.project_id
				where p.client_id is distinct from e.client_id),
			(select count(*) from tracking_time_entries e
				join catalog_tasks k on k.id = e.task_id
				where k.project_id is distinct from e.project_id),
			(select count(distinct project_id) from tracking_time_entries)
	`).Scan(&entries, &projectMismatches, &taskMismatches, &projects)
	if err != nil {
		t.Fatal(err)
	}
	if entries != 4 {
		t.Fatalf("imported %d entries, want 4", entries)
	}
	if projectMismatches != 0 {
		t.Fatalf("%d entries sit on a project of another client", projectMismatches)
	}
	if taskMismatches != 0 {
		t.Fatalf("%d entries sit on a task of another project", taskMismatches)
	}
	if projects != 3 {
		t.Fatalf("entries use %d projects, want 3 (Happy Kids, Arx Groep, no client)", projects)
	}

	var arxEntriesOnOneProject bool
	err = store.pool.QueryRow(t.Context(), `
		select count(distinct e.project_id) = 1
		from tracking_time_entries e
		join catalog_clients c on c.id = e.client_id
		where c.name = 'Arx Groep'
	`).Scan(&arxEntriesOnOneProject)
	if err != nil {
		t.Fatal(err)
	}
	if !arxEntriesOnOneProject {
		t.Fatal("Arx Groep entries are spread over more than one project")
	}

	var projectNames, taskNames string
	err = store.pool.QueryRow(t.Context(), `
		select
			(select string_agg(p.name || ' / ' || coalesce(c.name, '-'), ', ' order by p.id)
				from catalog_projects p left join catalog_clients c on c.id = p.client_id),
			(select string_agg(k.name || ' / ' || p.name, ', ' order by k.id)
				from catalog_tasks k join catalog_projects p on p.id = k.project_id)
	`).Scan(&projectNames, &taskNames)
	if err != nil {
		t.Fatal(err)
	}
	wantProjects := "Algemeen / Happy Kids, Algemeen (Arx Groep) / Arx Groep, Algemeen (no client) / -"
	if projectNames != wantProjects {
		t.Fatalf("projects = %q, want %q", projectNames, wantProjects)
	}
	wantTasks := "Overleg / Algemeen, Overleg (Arx Groep) / Algemeen (Arx Groep)"
	if taskNames != wantTasks {
		t.Fatalf("tasks = %q, want %q", taskNames, wantTasks)
	}
}

func TestCSVImportReusesProjectAlreadyNamedForItsClient(t *testing.T) {
	store, service := clientScopedImportFixture(t)
	_, err := store.pool.Exec(t.Context(), `
		insert into catalog_clients(id,workspace_id,name) values (10,1,'Happy Kids'),(20,1,'Arx Groep');
		insert into catalog_projects(id,workspace_id,client_id,name) values (100,1,10,'Algemeen'),(200,1,20,'Algemeen (Arx Groep)');
	`)
	if err != nil {
		t.Fatal(err)
	}
	importCSV(t, service, sameProjectNameTwoClientsCSV)

	var arxProjects []int64
	rows, err := store.pool.Query(t.Context(), `
		select distinct project_id from tracking_time_entries where client_id = 20
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		arxProjects = append(arxProjects, id)
	}
	if len(arxProjects) != 1 || arxProjects[0] != 200 {
		t.Fatalf("Arx Groep entries on projects %v, want [200]", arxProjects)
	}
}

func TestCSVReimportReusesClientScopedProjectsAndTasks(t *testing.T) {
	store, service := clientScopedImportFixture(t)
	importCSV(t, service, sameProjectNameTwoClientsCSV)
	importCSV(t, service, sameProjectNameTwoClientsCSV)

	var projects, tasks, distinctEntryProjects int
	err := store.pool.QueryRow(t.Context(), `
		select
			(select count(*) from catalog_projects),
			(select count(*) from catalog_tasks),
			(select count(distinct project_id) from tracking_time_entries)
	`).Scan(&projects, &tasks, &distinctEntryProjects)
	if err != nil {
		t.Fatal(err)
	}
	if projects != 3 || distinctEntryProjects != 3 {
		t.Fatalf("after re-import: %d projects, entries on %d projects; want 3 and 3", projects, distinctEntryProjects)
	}
	if tasks != 2 {
		t.Fatalf("after re-import: %d tasks, want 2 (Overleg for Happy Kids and for Arx Groep)", tasks)
	}
}

func TestArchiveImportKeepsSameNamedProjectsOfDifferentClientsApart(t *testing.T) {
	store := importIdentityFixture(t)
	ctx := t.Context()
	_, err := store.pool.Exec(ctx, `
		insert into catalog_clients(id,workspace_id,name) values (10,1,'Happy Kids');
		insert into catalog_projects(id,workspace_id,client_id,name) values (100,1,10,'Algemeen');
	`)
	if err != nil {
		t.Fatal(err)
	}
	happyKids, arx := int64(77), int64(78)
	cmd := app.ImportWorkspaceArchiveCommand{RequestedBy: 1, WorkspaceID: 1}
	cmd.Archive.Clients.Items = []app.ImportedClient{{ID: happyKids, Name: "Happy Kids"}, {ID: arx, Name: "Arx Groep"}}
	cmd.Archive.Projects.Items = []app.ImportedProject{
		{ID: 88, Name: "Algemeen", Active: true, ClientID: &happyKids},
		{ID: 89, Name: "Algemeen", Active: true, ClientID: &arx},
	}
	for range 2 {
		if err := store.ImportWorkspaceArchive(ctx, cmd); err != nil {
			t.Fatal(err)
		}
	}

	var projects string
	err = store.pool.QueryRow(ctx, `
		select string_agg(p.name || ' / ' || coalesce(c.name, '-'), ', ' order by lower(p.name))
		from catalog_projects p left join catalog_clients c on c.id = p.client_id
	`).Scan(&projects)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Algemeen / Happy Kids, Algemeen (Arx Groep) / Arx Groep"; projects != want {
		t.Fatalf("projects = %q, want %q", projects, want)
	}
}
